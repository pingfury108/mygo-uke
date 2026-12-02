//go:build ios

// Package avf bridges the AVFoundation calls iOS needs for import and export.
// The desktop build uses ffmpeg instead and never imports this package.
package avf

/*
#cgo CFLAGS: -fobjc-arc -fblocks -Wno-deprecated-declarations
#cgo LDFLAGS: -framework AVFoundation -framework CoreMedia -framework CoreVideo -framework AudioToolbox -framework Foundation
#include <stdlib.h>
#include "avf.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

func takeErr(value *C.char) error {
	if value == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(value))
	return errors.New(C.GoString(value))
}

func cString(value string) (*C.char, func()) {
	c := C.CString(value)
	return c, func() { C.free(unsafe.Pointer(c)) }
}

// Duration returns a media file's duration in seconds.
func Duration(path string) (float64, error) {
	cpath, free := cString(path)
	defer free()
	var cerr *C.char
	value := C.avf_duration(cpath, &cerr)
	if err := takeErr(cerr); err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, errors.New("avf: invalid duration")
	}
	return float64(value), nil
}

// ExtractPCM writes 16kHz mono signed 16-bit little-endian PCM for ASR.
func ExtractPCM(source, destination string) error {
	csrc, freeSrc := cString(source)
	defer freeSrc()
	cdst, freeDst := cString(destination)
	defer freeDst()
	var cerr *C.char
	if C.avf_extract_pcm(csrc, cdst, &cerr) != 0 {
		return takeErr(cerr)
	}
	return nil
}

// Reader decodes the source video at the export layout's size and 30fps.
// Frames come out as RGBA bytes, ready for ui.Bitmap.
type Reader struct {
	ref    *C.AVFReaderRef
	width  int
	height int
}

// OpenReader starts a video reader. The composition scales and crops the
// source to fill width×height, matching the ffmpeg feed on desktop.
func OpenReader(path string, width, height, fps int) (*Reader, error) {
	cpath, free := cString(path)
	defer free()
	var cerr *C.char
	ref := C.avf_reader_open(cpath, C.int(width), C.int(height), C.int(fps), &cerr)
	if err := takeErr(cerr); err != nil {
		return nil, err
	}
	if ref == nil {
		return nil, errors.New("avf: cannot open video reader")
	}
	return &Reader{ref: ref, width: width, height: height}, nil
}

// Next copies the next frame into dst and returns its presentation time.
// ok is false at the end of the video.
func (r *Reader) Next(dst []byte) (pts float64, ok bool, err error) {
	if r == nil || r.ref == nil {
		return 0, false, errors.New("avf: reader is closed")
	}
	need := r.width * r.height * 4
	if len(dst) < need {
		return 0, false, fmt.Errorf("avf: frame buffer has %d bytes, want %d", len(dst), need)
	}
	var stamp C.double
	var cerr *C.char
	result := C.avf_reader_next(
		r.ref, unsafe.Pointer(&dst[0]), C.int(need), &stamp, &cerr,
	)
	if err := takeErr(cerr); err != nil {
		return 0, false, err
	}
	return float64(stamp), result == 1, nil
}

// Close releases the reader.
func (r *Reader) Close() {
	if r == nil || r.ref == nil {
		return
	}
	C.avf_reader_close(r.ref)
	r.ref = nil
}

// Writer encodes RGBA frames with the system H.264 encoder.
type Writer struct {
	ref    *C.AVFWriterRef
	width  int
	height int
}

// NewWriter opens an MP4 writer at width×height, fps and bitrate.
func NewWriter(path string, width, height, fps, bitrate int) (*Writer, error) {
	cpath, free := cString(path)
	defer free()
	var cerr *C.char
	ref := C.avf_writer_open(
		cpath, C.int(width), C.int(height), C.int(fps), C.int(bitrate), &cerr,
	)
	if err := takeErr(cerr); err != nil {
		return nil, err
	}
	if ref == nil {
		return nil, errors.New("avf: cannot open video writer")
	}
	return &Writer{ref: ref, width: width, height: height}, nil
}

// Append encodes one RGBA frame at index/fps.
func (w *Writer) Append(rgba []byte, index int) error {
	if w == nil || w.ref == nil {
		return errors.New("avf: writer is closed")
	}
	need := w.width * w.height * 4
	if len(rgba) < need {
		return fmt.Errorf("avf: frame has %d bytes, want %d", len(rgba), need)
	}
	var cerr *C.char
	if C.avf_writer_append(
		w.ref, unsafe.Pointer(&rgba[0]), C.int(w.width*4), C.int(index), &cerr,
	) != 0 {
		return takeErr(cerr)
	}
	return nil
}

// Close finishes the MP4.
func (w *Writer) Close() error {
	if w == nil || w.ref == nil {
		return nil
	}
	var cerr *C.char
	result := C.avf_writer_close(w.ref, &cerr)
	w.ref = nil
	if err := takeErr(cerr); err != nil {
		return err
	}
	if result != 0 {
		return errors.New("avf: writer did not finish")
	}
	return nil
}

// Abort cancels the writer and removes its unfinished file.
func (w *Writer) Abort() {
	if w == nil || w.ref == nil {
		return
	}
	C.avf_writer_abort(w.ref)
	w.ref = nil
}

// Mux puts the source's audio track on the rendered video.
func Mux(video, source, output string, audioBitrate int) error {
	cvideo, freeVideo := cString(video)
	defer freeVideo()
	csource, freeSource := cString(source)
	defer freeSource()
	cout, freeOut := cString(output)
	defer freeOut()
	var cerr *C.char
	if C.avf_mux(cvideo, csource, cout, C.int(audioBitrate), &cerr) != 0 {
		return takeErr(cerr)
	}
	return nil
}
