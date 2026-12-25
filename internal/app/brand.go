// Package app contains the product modules.
package app

import "github.com/imranbru99/openjarvis-alternative-source-code/internal/platform"

// Brand is the product description used on every page.
var Brand = platform.Brand{
	Name: "Majordomo", Tagline: "A personal AI that uses your own hardware first",
	Description: "Majordomo is a self-hosted, local-first AI assistant. It answers from your documents, prepares daily briefings and sends each request to your own machines before any cloud model.",
	Repo:        "https://github.com/imranbru99/openjarvis-alternative-source-code",
	Features: []platform.Feature{
		{Icon: "cpu", Title: "Local-first routing", Text: "Register the machines that run your models. Each assistant prefers local nodes, may use the cloud as a backup, or never leaves your network."},
		{Icon: "chart", Title: "Energy and cost ledger", Text: "Every answer records its node, time, tokens, estimated energy and price, so you can compare models with your own workload."},
		{Icon: "book", Title: "Private library", Text: "Add notes, policies and manuals. Ranked full-text search finds the passage, and answers name the document."},
		{Icon: "bell", Title: "Daily briefings", Text: "A scheduled summary of due tasks and fresh headlines from the RSS feeds you choose."},
		{Icon: "check", Title: "Tasks by conversation", Text: "Ask what is due or add a task in plain words. The same list is available in the panel and the API."},
		{Icon: "shield", Title: "Health checks and fallback", Text: "Nodes are checked every two minutes. When one stops answering, the next allowed node takes over."},
	},
	FAQ: []platform.QA{
		{Q: "Which model servers work?", A: "Any server with an OpenAI-compatible API, including Ollama, llama.cpp, vLLM, LM Studio and the common cloud providers."},
		{Q: "What happens without a model?", A: "A built-in rule-based planner still searches your library, lists and adds tasks, reads feeds, calculates and prepares briefings."},
		{Q: "How is energy calculated?", A: "Node power in watts multiplied by the time the run took. It is an estimate based on the figure you enter, not a meter reading."},
		{Q: "Can an assistant be kept offline?", A: "Yes. Set its routing to local only. If no local node is healthy, the run stops instead of using the cloud."},
		{Q: "Is Majordomo the same as OpenJarvis?", A: "No. It is an independent project with its own code and has no connection to the OpenJarvis team."},
	},
	Plans: []platform.Plan{
		{Key: "home", Name: "Home", Blurb: "One household or desk.", Limits: map[string]int64{"runs": 100, "seats": 2, "nodes": 2, "documents": 25}, Perks: []string{"100 requests a month", "2 model nodes", "25 documents", "2 seats"}},
		{Key: "office", Name: "Office", Blurb: "A small team on shared hardware.", Price: 1900, Limits: map[string]int64{"runs": 3000, "seats": 12, "nodes": 10, "documents": 1000}, Perks: []string{"3,000 requests a month", "10 model nodes", "1,000 documents", "12 seats"}},
		{Key: "estate", Name: "Estate", Blurb: "Many teams, many machines.", Price: 7900, Limits: map[string]int64{"runs": -1, "seats": -1, "nodes": -1, "documents": -1}, Perks: []string{"Unlimited requests", "Unlimited nodes", "Unlimited documents", "Unlimited seats"}},
	},
	Nav: []platform.NavItem{
		{Href: "/app/ask", Label: "Ask", Icon: "chat", Min: "viewer"}, {Href: "/app/runs", Label: "History", Icon: "list", Min: "viewer"}, {Href: "/app/ledger", Label: "Ledger", Icon: "chart", Min: "viewer"},
		{Href: "/app/tasks", Label: "Tasks", Icon: "check", Min: "viewer"}, {Href: "/app/documents", Label: "Library", Icon: "book", Min: "viewer"}, {Href: "/app/briefings", Label: "Briefings", Icon: "clock", Min: "viewer"},
		{Href: "/app/feeds", Label: "Feeds", Icon: "globe", Min: "viewer"}, {Href: "/app/assistants", Label: "Assistants", Icon: "bolt", Min: "viewer"}, {Href: "/app/nodes", Label: "Model nodes", Icon: "cpu", Min: "manager"},
	},
	Metrics: map[string]string{"runs": "requests"},
	Post: platform.Post{Title: "Small models for small questions", Summary: "Most daily questions do not need the largest machine.",
		Body: "Turning a note into a list, finding a date in a letter or shortening a paragraph are modest jobs. A small model on a computer you own often does them well enough.\n\nFind out for yourself. Take twenty questions from your last week, ask the small model first and mark the answers you would have used. Send only the kinds that failed to a larger one.\n\nMajordomo keeps a record of what each answer took. After a month you no longer have to argue about it, because you can read it."},
	About:     []string{"Many everyday questions do not need a large remote model. Majordomo sends them to the computer you already own and keeps a record of what each answer took.", "Your documents, tasks and conversations stay in one database file on your server."},
	DocsIntro: "Use the REST API to ask questions, manage tasks and documents, and read the ledger.",
}
