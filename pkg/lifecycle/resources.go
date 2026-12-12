package lifecycle

import (
	"context"
	"esx/pkg/logging"
	"fmt"
	"io"
	"sync"
)

// TrackResource registers resources created by process-level infrastructure.
// Entrypoints defer CloseResources before starting servers/workers, so their
// own drain and shutdown defers run before these shared clients are closed.
var resources struct {
	sync.Mutex
	closers []io.Closer
}

// TrackResource registers a resource to close at shutdown.
func TrackResource(closer io.Closer) {
	resources.Lock()
	defer resources.Unlock()
	resources.closers = append(resources.closers, closer)
}

// CloseResources closes tracked resources in reverse registration order, so dependents close first.
func CloseResources() {
	resources.Lock()
	closers := resources.closers
	resources.closers = nil
	resources.Unlock()
	for i := len(closers) - 1; i >= 0; i-- {
		if err := closers[i].Close(); err != nil {
			logging.WithContext(context.Background()).Errorw("close shared resource failed",
				logging.Field("resource", fmt.Sprintf("%T", closers[i])), logging.Field("error_type", fmt.Sprintf("%T", err)))
		}
	}
}

// closeResourceFunc adapts a func to io.Closer.
type closeResourceFunc func()

// Close runs the function.
func (f closeResourceFunc) Close() error { f(); return nil }
