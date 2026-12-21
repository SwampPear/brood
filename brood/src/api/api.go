package api

import (
	"net"
	"net/http"

	"github.com/SwampPear/brood/brood/src/app"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
)

// Returns brood's api server, which answers this computer alone, and of the pages in a browser only those on the origins. It serves the built site in the folder beside the api, when there is one.
func Server(a *app.App, userOf func(net.Conn) users.User, origins []string, siteFolder string) *http.Server {
	routes := http.NewServeMux()

	// routes
	routes.Handle("GET /api/status", httpserver.JSON(a.Status))
	routes.Handle("GET /api/config", httpserver.JSON(a.Config))
	routes.Handle("PUT /api/profile", httpserver.JSON(a.OpenProfile))
	routes.Handle("POST /api/profiles", httpserver.JSON(a.CreateProfile))
	routes.Handle("PUT /api/profiles/{name}", httpserver.JSONFor("name", a.ChangeProfile))
	routes.Handle("GET /api/agents", httpserver.JSON(a.Agents))
	routes.Handle("POST /api/agents/run", httpserver.JSON(a.RunAgent))
	routes.Handle("GET /api/automations", httpserver.JSON(a.Automations))
	routes.Handle("POST /api/automations/run", httpserver.JSON(a.RunAutomation))
	routes.Handle("DELETE /api/automations/run", httpserver.JSON(a.StopAutomation))
	routes.Handle("GET /api/branches", httpserver.JSON(a.Branches))
	routes.Handle("POST /api/branches", httpserver.JSON(a.CreateBranch))
	routes.Handle("GET /api/events", httpserver.EventStream(a.Events))
	routes.Handle("GET /api/extensions", httpserver.JSON(a.Extensions))
	routes.Handle("GET /api/files", httpserver.JSON(a.ReadFile))
	routes.Handle("PUT /api/files", httpserver.JSON(a.WriteFile))
	routes.Handle("POST /api/files", httpserver.JSON(a.CreateFile))
	routes.Handle("DELETE /api/files", httpserver.JSON(a.DeleteFile))
	routes.Handle("GET /api/files/image", httpserver.JSON(a.FileImage))
	routes.Handle("PUT /api/files/move", httpserver.JSON(a.MoveFile))
	routes.Handle("POST /api/folders", httpserver.JSON(a.CreateFolder))
	routes.Handle("DELETE /api/folders", httpserver.JSON(a.DeleteFolder))
	routes.Handle("POST /api/folders/choose", httpserver.JSON(a.ChooseFolder))
	routes.Handle("GET /api/inbox", httpserver.JSON(a.Inbox))
	routes.Handle("DELETE /api/inbox", httpserver.JSON(a.DismissQuestion))
	routes.Handle("POST /api/inbox/answer", httpserver.JSON(a.AnswerQuestion))
	routes.Handle("POST /api/decide", httpserver.JSON(a.Decide))
	routes.Handle("POST /api/generate", httpserver.JSON(a.Generate))
	routes.Handle("GET /api/models/settings", httpserver.JSON(a.ModelSettings))
	routes.Handle("PUT /api/models/settings", httpserver.JSON(a.ChangeModelSettings))
	routes.Handle("GET /api/projects", httpserver.JSON(a.Projects))
	routes.Handle("POST /api/projects", httpserver.JSON(a.CreateProject))
	routes.Handle("DELETE /api/projects", httpserver.JSON(a.DeleteProject))
	routes.Handle("PUT /api/projects/open", httpserver.JSON(a.OpenProject))
	routes.Handle("PUT /api/projects/rename", httpserver.JSON(a.RenameProject))
	routes.Handle("POST /api/repos", httpserver.JSON(a.CreateRepo))
	routes.Handle("DELETE /api/repos", httpserver.JSON(a.DeleteRepo))
	routes.Handle("GET /api/terminal-agents", httpserver.JSON(a.TerminalAgents))
	routes.Handle("GET /api/terminals", httpserver.JSON(a.Terminals))
	routes.Handle("DELETE /api/terminals", httpserver.JSON(a.FinishTerminal))
	routes.Handle("GET /api/terminals/socket", httpserver.SocketFor(a.AttachTerminal))
	routes.Handle("GET /api/tree", httpserver.JSON(a.Tree))
	routes.Handle("POST /api/worktrees", httpserver.JSON(a.OpenBranch))
	routes.Handle("DELETE /api/worktrees", httpserver.JSON(a.RemoveWorktree))
	routes.Handle("POST /api/users", httpserver.JSON(a.AddUser))
	routes.Handle("DELETE /api/users", httpserver.JSON(a.RemoveUser))
	routes.Handle("/mcp/{token}", httpserver.MCPFor("token", a.AgentTools))

	// guards
	guarded := httpserver.CORS(origins, routes)
	guarded = httpserver.OnlyKnownPages(origins, guarded)

	// an extension's files, for a page in a sandboxed frame: its origin is null, which the guards above refuse, and the files hold nothing private
	all := http.NewServeMux()
	all.Handle("GET /extensions.js", httpserver.JSON(a.ExtensionsSDK))
	all.Handle("GET /extensions/{path...}", httpserver.JSONFor("path", a.ExtensionFile))
	all.Handle("/api/", guarded)
	all.Handle("/mcp/", guarded)

	// the site's files, which a browser asks for before any page of it has an origin
	all.Handle("/", httpserver.Site(siteFolder))

	return httpserver.Server(httpserver.OnlyThisComputer(all), userOf)
}
