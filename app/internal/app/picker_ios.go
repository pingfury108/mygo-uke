//go:build ios

package app

import (
	"context"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/imagepicker"
)

// pickVideoFiles asks whether to take the video from the photo library or
// from the Files app: the pickers are separate on iOS.
func (a *app) pickVideoFiles(ctx context.Context) ([]string, error) {
	choice, err := pickSource("选择弹唱视频")
	if err != nil || choice < 0 || choice > 1 {
		return nil, err
	}
	if choice == 0 {
		return imagepicker.Pick(ctx, imagepicker.Options{Kind: imagepicker.Videos})
	}
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  "选择弹唱视频",
		Filters: []mygo.FileFilter{{
			Name:       "视频或音频",
			Extensions: []string{"mov", "mp4", "m4v", "mkv", "mp3", "m4a", "wav", "flac"},
		}},
	})
}

func (a *app) pickChartImages(ctx context.Context) ([]string, error) {
	choice, err := pickSource("导入曲谱图片")
	if err != nil || choice < 0 || choice > 1 {
		return nil, err
	}
	if choice == 0 {
		return imagepicker.Pick(ctx, imagepicker.Options{Kind: imagepicker.Images})
	}
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.win,
		Title:  "导入曲谱图片",
		Filters: []mygo.FileFilter{{
			Name:       "曲谱图片",
			Extensions: []string{"png", "jpg", "jpeg", "webp"},
		}},
	})
}

func pickSource(title string) (int, error) {
	result, err := mygo.Dialog.Message(mygo.MessageOptions{
		Title:         title,
		Message:       "从哪里选择？",
		Buttons:       []string{"照片", "文件", "取消"},
		DefaultButton: 0,
		CancelButton:  2,
	})
	if err != nil {
		return 0, err
	}
	return result.Button, nil
}
