package app

import (
	"github.com/SwampPear/brood/brood/src/lib/extensions"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
)

// Returns the extensions in brood's data folder, by name.
func (a *App) Extensions(_ users.User, _ struct{}) ([]extensions.Extension, error) {
	return extensions.ReadAll(a.extensionsFolder)
}

// Returns what an extension's page imports to reach brood.
func (a *App) ExtensionsSDK(_ users.User, _ struct{}) (httpserver.FramedContent, error) {
	return httpserver.FramedContent{Type: "text/javascript; charset=utf-8", Bytes: extensions.SDK}, nil
}

// Returns one file of an extension, its path starting with the extension's name.
func (a *App) ExtensionFile(_ users.User, path string, _ struct{}) (httpserver.FramedContent, error) {
	mediaType, content, err := extensions.ReadFile(a.extensionsFolder, path)

	return httpserver.FramedContent{Type: mediaType, Bytes: content}, err
}
