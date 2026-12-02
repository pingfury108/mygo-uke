//go:build ios

package app

import "github.com/egoist/mygo"

// previewFile shows the share sheet on iOS, where there is no "open with"
// preview call.
func previewFile(path string) error {
	return mygo.Share(mygo.ShareOptions{Files: []string{path}})
}
