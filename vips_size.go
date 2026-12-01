package main

/*
#cgo pkg-config: vips
#include <vips/vips.h>

static int get_image_dimensions(const void *buf, size_t len, int *width, int *height) {
	VipsImage *image = vips_image_new_from_buffer(buf, len, "", NULL);
	if (image == NULL) {
		vips_error_clear();
		return -1;
	}
	*width = vips_image_get_width(image);
	*height = vips_image_get_height(image);
	g_object_unref(image);
	return 0;
}
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

func imageDimensions(buf []byte) (int64, int64, error) {
	if len(buf) == 0 {
		return 0, 0, errors.New("empty image buffer")
	}

	var width, height C.int
	result := C.get_image_dimensions(unsafe.Pointer(&buf[0]), C.size_t(len(buf)), &width, &height)
	runtime.KeepAlive(buf)
	if result != 0 {
		return 0, 0, errors.New("unable to read image dimensions")
	}

	return int64(width), int64(height), nil
}
