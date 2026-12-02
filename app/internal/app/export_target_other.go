//go:build !ios

package app

import "github.com/egoist/mygo"

// exportTarget asks the user where to write the export on desktop.
func (a *app) exportTarget(name string) (string, error) {
	return mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.win,
		Title:       "导出成片",
		DefaultPath: name,
		Filters:     []mygo.FileFilter{{Name: "MP4 视频", Extensions: []string{"mp4"}}},
	})
}

// shareExport does nothing on desktop: the file is already where the user
// asked for it.
func shareExport(string, string) error {
	return nil
}
