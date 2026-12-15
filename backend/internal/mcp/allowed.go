package mcp

import (
	"slices"
	"strings"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

// Allowed is every route the api tool may call; a route not named here is refused with this list.
//
// Denied by not being here, and why:
//
//	/api/profiles                who the person is and how the app looks are theirs to change
//	/api/projects writes         making, opening, linking, renaming and deleting moves the ground under the person
//	/api/repos                   making and deleting a repo is the person's call
//	POST /api/folders/choose     opens a native dialog on the person's screen
//	/api/connectors              the tokens and the accounts they belong to are the person's
//	/api/terminal                a shell opening or ending somebody's shell
//	/api/tree, /api/doc          these reach the project open in the app, which may not be the agent's; the document tools reach the agent's own
var Allowed = []string{
	"GET /api/config",
	"GET /api/projects",
	"GET /api/terminal-agents",
}

func assertAllowed(method, route string) error {
	if !slices.Contains(Allowed, method+" "+route) {
		return apperr.Invalidf("%s %s is not a route you can call. These are: %s", method, route, strings.Join(Allowed, ", "))
	}
	return nil
}
