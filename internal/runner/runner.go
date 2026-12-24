// Package runner queues agent work, stores every step and streams progress.
package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/imranbru99/openjarvis-alternative-source-code/internal/agent"
	"github.com/imranbru99/openjarvis-alternative-source-code/internal/platform"
)

type Row = platform.Row

// Job is a prepared run.
type Job struct {
	Model    agent.Model
	Fallback []agent.Model // tried in order when the first model fails
	Task     agent.Task
}

// Runner executes runs in the background.
type Runner struct {
	App     *platform.App
	Prepare func(run Row) (Job, error)
	Done    func(run Row, res agent.Result)
	wake    chan struct{}
	mu      sync.Mutex
	cancel  map[int64]context.CancelFunc
}

const schema = `
CREATE TABLE IF NOT EXISTS runs(id INTEGER PRIMARY KEY, workspace_id INTEGER NOT NULL, user_id INTEGER NOT NULL DEFAULT 0, kind TEXT NOT NULL DEFAULT 'task', ref_id INTEGER NOT NULL DEFAULT 0, goal TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'queued', engine TEXT NOT NULL DEFAULT '', answer TEXT NOT NULL DEFAULT '', error TEXT NOT NULL DEFAULT '', tokens INTEGER NOT NULL DEFAULT 0, millis INTEGER NOT NULL DEFAULT 0, share TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, finished_at INTEGER);
CREATE INDEX IF NOT EXISTS ix_runs ON runs(workspace_id,id);
CREATE INDEX IF NOT EXISTS ix_runs_status ON runs(status);
CREATE TABLE IF NOT EXISTS run_steps(id INTEGER PRIMARY KEY, run_id INTEGER NOT NULL REFERENCES runs(id) ON DELETE CASCADE, kind TEXT NOT NULL, title TEXT NOT NULL, input TEXT NOT NULL DEFAULT '', output TEXT NOT NULL DEFAULT '', millis INTEGER NOT NULL DEFAULT 0, tokens INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_steps ON run_steps(run_id,id);
CREATE TABLE IF NOT EXISTS run_files(id INTEGER PRIMARY KEY, run_id INTEGER NOT NULL REFERENCES runs(id) ON DELETE CASCADE, workspace_id INTEGER NOT NULL, name TEXT NOT NULL, content TEXT NOT NULL, created_at INTEGER NOT NULL, UNIQUE(run_id,name));
`

// New creates the runner, its tables and its pages.
func New(a *platform.App) (*Runner, error) {
	if _, err := a.DB.Exec(schema); err != nil {
		return nil, err
	}
	r := &Runner{App: a, wake: make(chan struct{}, 1), cancel: map[int64]context.CancelFunc{}}
	r.routes()
	return r, nil
}

// ModelFor resolves the model of a workspace, then the shared one.
func ModelFor(a *platform.App, ws Row) agent.Model {
	if ws.S("llm_base") != "" && ws.S("llm_model") != "" {
		return agent.Model{Base: ws.S("llm_base"), Name: ws.S("llm_model"), Key: a.Open(ws.S("llm_key")), AllowPrivate: a.Cfg.AllowPrivateNet}
	}
	return agent.Model{Base: a.Cfg.LLMBase, Name: a.Cfg.LLMModel, Key: a.Cfg.LLMKey, AllowPrivate: true}
}

// Enqueue checks the plan and adds a run.
func (r *Runner) Enqueue(ws, user int64, kind string, ref int64, goal string) (int64, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" || len(goal) > 20000 {
		return 0, platform.UserError("Describe the work in up to 20,000 characters.")
	}
	if err := r.App.CheckQuota(ws, "runs"); err != nil {
		return 0, err
	}
	id, err := r.App.DB.Insert("runs", Row{"workspace_id": ws, "user_id": user, "kind": kind, "ref_id": ref, "goal": goal, "created_at": platform.Now()})
	if err != nil {
		return 0, err
	}
	r.App.Meter(ws, "runs", 1)
	select {
	case r.wake <- struct{}{}:
	default:
	}
	return id, nil
}

// Start runs the worker pool until ctx ends.
func (r *Runner) Start(ctx context.Context, workers int) {
	_, _ = r.App.DB.Run("UPDATE runs SET status='queued' WHERE status='running'")
	_, _ = r.App.DB.Run("DELETE FROM run_steps WHERE run_id IN(SELECT id FROM runs WHERE status='queued')")
	for range workers {
		go func() {
			t := time.NewTicker(2 * time.Second)
			defer t.Stop()
			for {
				row, err := r.App.DB.One("UPDATE runs SET status='running' WHERE id=(SELECT id FROM runs r WHERE status='queued' AND NOT (kind='chat' AND EXISTS(SELECT 1 FROM runs p WHERE p.kind='chat' AND p.ref_id=r.ref_id AND p.id<r.id AND p.status IN('queued','running'))) ORDER BY id LIMIT 1) RETURNING *")
				if err != nil {
					slog.Error("claim run", "err", err)
				}
				if row != nil {
					r.execute(ctx, row)
					continue
				}
				select {
				case <-ctx.Done():
					return
				case <-r.wake:
				case <-t.C:
				}
			}
		}()
	}
}

func (r *Runner) publish(run Row, event string, data Row) {
	data["run_id"] = run.I("id")
	r.App.Hub.Publish(fmt.Sprintf("ws:%d", run.I("workspace_id")), event, data)
}

func (r *Runner) execute(parent context.Context, run Row) {
	id, at := run.I("id"), time.Now()
	ctx, stop := context.WithTimeout(parent, 10*time.Minute)
	r.mu.Lock()
	r.cancel[id] = stop
	r.mu.Unlock()
	defer func() { stop(); r.mu.Lock(); delete(r.cancel, id); r.mu.Unlock() }()
	r.publish(run, "run", Row{"status": "running"})
	res, err := func() (res agent.Result, err error) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("run panic", "run", id, "value", v)
				err = errors.New("internal error")
			}
		}()
		job, err := r.Prepare(run)
		if err != nil {
			return res, err
		}
		job.Task.Tools = append(job.Task.Tools, r.fileTool(run))
		emit := func(s agent.Step) {
			sid, _ := r.App.DB.Insert("run_steps", Row{"run_id": id, "kind": s.Kind, "title": s.Title, "input": s.Input, "output": s.Output, "millis": s.Millis, "tokens": s.Tokens, "created_at": platform.Now()})
			r.publish(run, "step", Row{"id": sid, "kind": s.Kind, "title": s.Title, "input": s.Input, "output": s.Output, "millis": s.Millis})
		}
		for _, m := range append([]agent.Model{job.Model}, job.Fallback...) {
			if res, err = agent.Run(ctx, m, job.Task, emit); err == nil || ctx.Err() != nil {
				return res, err
			}
			emit(agent.Step{Kind: "error", Title: "Model " + m.Name + " failed", Output: err.Error()})
		}
		return res, err
	}()
	if parent.Err() != nil {
		return // the server is stopping; the run restarts on the next launch
	}
	status, msg := "done", ""
	if err != nil {
		status, msg = "failed", err.Error()
		if errors.Is(ctx.Err(), context.Canceled) {
			status, msg = "cancelled", "Stopped by a person."
		}
	}
	_, _ = r.App.DB.Run("UPDATE runs SET status=?,engine=?,answer=?,error=?,tokens=?,millis=?,finished_at=? WHERE id=?", status, res.Engine, res.Answer, msg, res.Tokens, time.Since(at).Milliseconds(), platform.Now(), id)
	run, _ = r.App.DB.One("SELECT * FROM runs WHERE id=?", id)
	if run == nil {
		return
	}
	if r.Done != nil {
		r.Done(run, res)
	}
	r.publish(run, "run", Row{"status": status, "answer": res.Answer, "error": msg})
	if u := run.I("user_id"); u > 0 && run.S("kind") != "chat" {
		word := "Finished: "
		if status != "done" {
			word = "Stopped: "
		}
		r.App.Notify(u, word+platform.Trunc(70, run.S("goal")), fmt.Sprintf("/app/runs/%d", id))
	}
}

var nameRe = regexp.MustCompile(`[^A-Za-z0-9._ -]+`)

func (r *Runner) fileTool(run Row) agent.Tool {
	return agent.Tool{Name: "write_file", Desc: "Save a text deliverable such as a Markdown report, CSV or code file.", Params: map[string]string{"name": "File name with extension", "content": "Full file content"}, Run: func(_ context.Context, a map[string]string) (string, error) {
		n := strings.Trim(nameRe.ReplaceAllString(filepath.Base(a["name"]), "-"), ". ")
		if n == "" || len(n) > 120 || a["content"] == "" || len(a["content"]) > 1<<20 {
			return "", errors.New("give a short file name and up to 1 MB of text")
		}
		if r.App.DB.Int("SELECT COUNT(*) FROM run_files WHERE run_id=?", run.I("id")) >= 30 {
			return "", errors.New("a run can save up to 30 files")
		}
		_, err := r.App.DB.Run("INSERT INTO run_files(run_id,workspace_id,name,content,created_at) VALUES(?,?,?,?,?) ON CONFLICT(run_id,name) DO UPDATE SET content=excluded.content", run.I("id"), run.I("workspace_id"), n, a["content"], platform.Now())
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Saved %s (%d characters).", n, len([]rune(a["content"]))), nil
	}}
}

// Load returns a run with its steps and files.
func (r *Runner) Load(run Row) Row {
	st, _ := r.App.DB.All("SELECT * FROM run_steps WHERE run_id=? ORDER BY id", run.I("id"))
	fs, _ := r.App.DB.All("SELECT id,name,length(content) AS size,created_at FROM run_files WHERE run_id=? ORDER BY id", run.I("id"))
	return Row{"Run": run, "Steps": st, "Files": fs, "Live": run.S("status") == "queued" || run.S("status") == "running"}
}

func (r *Runner) routes() {
	a := r.App
	one := func(c *platform.Ctx) (Row, error) { return a.Record("runs", c.WSID(), c.ID("id")) }
	a.Member("GET /app/runs", "viewer", func(c *platform.Ctx) error {
		q, args := "SELECT r.*,u.name FROM runs r LEFT JOIN users u ON u.id=r.user_id WHERE r.workspace_id=?", []any{c.WSID()}
		if s := c.F("status"); s != "" {
			q, args = q+" AND r.status=?", append(args, s)
		}
		if s := c.F("q"); s != "" {
			q, args = q+" AND r.goal LIKE ?", append(args, "%"+s+"%")
		}
		rs, err := a.DB.All(q+" ORDER BY r.id DESC LIMIT 100", args...)
		if err != nil {
			return err
		}
		return c.Render("runs", Row{"Title": "Runs", "Rows": rs, "Status": c.F("status"), "Q": c.F("q"), "Statuses": []string{"queued", "running", "done", "failed", "cancelled"}})
	})
	a.Member("GET /app/runs/{id}", "viewer", func(c *platform.Ctx) error {
		run, err := one(c)
		if err != nil {
			return err
		}
		d := r.Load(run)
		d["Title"], d["Base"] = "Run "+run.S("id"), a.Cfg.BaseURL
		return c.Render("run", d)
	})
	a.Member("POST /app/runs/{id}/{do}", "editor", func(c *platform.Ctx) error {
		run, err := one(c)
		if err != nil {
			return err
		}
		back := "/app/runs/" + c.R.PathValue("id")
		switch c.R.PathValue("do") {
		case "stop":
			_, _ = a.DB.Run("UPDATE runs SET status='cancelled',finished_at=? WHERE id=? AND status='queued'", platform.Now(), run.I("id"))
			r.mu.Lock()
			if f := r.cancel[run.I("id")]; f != nil {
				f()
			}
			r.mu.Unlock()
			return c.Go(back, "Stopping the run.")
		case "again":
			id, err := r.Enqueue(c.WSID(), c.UID(), run.S("kind"), run.I("ref_id"), run.S("goal"))
			if err != nil {
				return err
			}
			return c.Go(fmt.Sprintf("/app/runs/%d", id), "Started again.")
		case "share":
			s := ""
			if run.S("share") == "" {
				s = platform.Token(12)
			}
			_, _ = a.DB.Run("UPDATE runs SET share=? WHERE id=?", s, run.I("id"))
			c.Audit("run.share", fmt.Sprintf("%d shared=%t", run.I("id"), s != ""))
			return c.Go(back, "Sharing updated.")
		}
		return platform.ErrNotFound
	})
	a.Member("GET /app/files/{id}", "viewer", func(c *platform.Ctx) error {
		f, err := a.Record("run_files", c.WSID(), c.ID("id"))
		if err != nil {
			return err
		}
		return download(c, f)
	})
	a.Public("GET /s/{token}", func(c *platform.Ctx) error {
		run, _ := a.DB.One("SELECT * FROM runs WHERE share=? AND share<>''", c.R.PathValue("token"))
		if run == nil {
			return platform.ErrNotFound
		}
		d := r.Load(run)
		d["Title"] = platform.Trunc(80, run.S("goal"))
		return c.Render("shared", d)
	})
	a.Public("GET /s/{token}/files/{id}", func(c *platform.Ctx) error {
		f, _ := a.DB.One("SELECT f.* FROM run_files f JOIN runs r ON r.id=f.run_id WHERE r.share=? AND r.share<>'' AND f.id=?", c.R.PathValue("token"), c.ID("id"))
		if f == nil {
			return platform.ErrNotFound
		}
		return download(c, f)
	})
	a.API("GET /api/v1/runs/{id}", "viewer", func(c *platform.Ctx) error {
		run, err := one(c)
		if err != nil {
			return err
		}
		d := r.Load(run)
		return c.JSON(200, Row{"run": run, "steps": d["Steps"], "files": d["Files"]})
	})
	a.API("GET /api/v1/runs", "viewer", func(c *platform.Ctx) error {
		rs, err := a.DB.All("SELECT * FROM runs WHERE workspace_id=? ORDER BY id DESC LIMIT 50", c.WSID())
		if err != nil {
			return err
		}
		return c.JSON(200, Row{"data": rs})
	})
	a.API("POST /api/v1/runs", "editor", func(c *platform.Ctx) error {
		var in struct {
			Goal string `json:"goal"`
			Ref  int64  `json:"ref_id"`
		}
		if json.NewDecoder(c.R.Body).Decode(&in) != nil {
			return platform.UserError("Send a JSON object with a goal.")
		}
		id, err := r.Enqueue(c.WSID(), c.UID(), "task", in.Ref, in.Goal)
		if err != nil {
			return err
		}
		return c.JSON(202, Row{"id": id, "status": "queued", "url": fmt.Sprintf("%s/api/v1/runs/%d", a.Cfg.BaseURL, id)})
	})
}

func download(c *platform.Ctx, f Row) error {
	c.W.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.W.Header().Set("Content-Disposition", `attachment; filename="`+f.S("name")+`"`)
	_, err := c.W.Write([]byte(f.S("content")))
	return err
}
