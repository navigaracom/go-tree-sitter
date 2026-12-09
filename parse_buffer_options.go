package tree_sitter

/*
#cgo CFLAGS: -Iinclude -Isrc -std=c11 -D_POSIX_C_SOURCE=200112L -D_DEFAULT_SOURCE
#include <tree_sitter/api.h>

extern bool parserProgressCallback(TSParseState *state);

typedef struct {
	const char *text;
	uint32_t length;
} bufferInput;

static const char *readBuffer(void *payload, uint32_t byte_index, TSPoint position, uint32_t *bytes_read) {
	bufferInput *input = payload;
	if (byte_index >= input->length) {
		*bytes_read = 0;
		return "";
	}
	*bytes_read = input->length - byte_index;
	return input->text + byte_index;
}

static TSTree *parseBuffer(TSParser *self, const TSTree *old_tree, const char *text, uint32_t length, void *progress_payload) {
	bufferInput buffer = {text, length};
	TSInput input = {&buffer, readBuffer, TSInputEncodingUTF8, NULL};
	TSParseOptions options = {0};
	if (progress_payload != NULL) {
		options.payload = progress_payload;
		options.progress_callback = parserProgressCallback;
	}
	return ts_parser_parse_with_options(self, old_tree, input, options);
}
*/
import "C"

import (
	"runtime"
	"unsafe"

	"github.com/mattn/go-pointer"
)

// ParseBufferWithOptions parses UTF-8 text the caller holds in one slice, like
// [Parser.Parse], but hands Tree-sitter pointers into the slice instead of copying it
// on every read. It takes [ParseOptions], so a progress callback can still halt the
// parse; it returns nil under the same conditions as [Parser.ParseWithOptions].
//
// text must not be modified until the call returns. The returned tree does not
// reference it.
func (p *Parser) ParseBufferWithOptions(text []byte, oldTree *Tree, options *ParseOptions) *Tree {
	var cOldTree *C.TSTree
	if oldTree != nil {
		cOldTree = oldTree._inner
	}

	// Empty input needs a nil pointer: &text[0] would panic.
	var cText *C.char
	if len(text) > 0 {
		cText = (*C.char)(unsafe.Pointer(&text[0]))
	}

	var progressPayload unsafe.Pointer
	if options != nil {
		progressPayload = pointer.Save(options)
		defer pointer.Unref(progressPayload)
	}

	cNewTree := C.parseBuffer(p._inner, cOldTree, cText, C.uint32_t(len(text)), progressPayload)
	// Tree-sitter reads text only during the call; keep it reachable until then.
	runtime.KeepAlive(text)

	if cNewTree != nil {
		return newTree(cNewTree)
	}
	return nil
}
