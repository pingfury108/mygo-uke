//go:build !ios

package app

import (
	"context"

	"github.com/egoist/mygo"
)

func (a *app) pickVideoFiles(context.Context) ([]string, error) {
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  "选择弹唱视频",
		Filters: []mygo.FileFilter{{
			Name:       "视频或音频",
			Extensions: []string{"mov", "mp4", "m4v", "mkv", "mp3", "m4a", "wav", "flac"},
		}},
	})
}

func (a *app) pickChartImages(context.Context) ([]string, error) {
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  "导入曲谱图片",
		Filters: []mygo.FileFilter{{
			Name:       "曲谱图片",
			Extensions: []string{"png", "jpg", "jpeg", "webp"},
		}},
	})
}
