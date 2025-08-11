package agent

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/pastdev/gbw/pkg/log"
)

const (
	DefaultTimeout = 1 * time.Hour
)

type Agent struct {
	Timeout time.Duration
}

type Option func(*Agent)

func (a *Agent) Start() error {
	listener, err := a.start()
	if err != nil {
		return err
	}
	defer func() { _ = listener.Close() }()

	http.HandleFunc("/", handleBase)
	log.Info().Str("addr", listener.Addr().String()).Msg("server started")
	if err := http.Serve(listener, nil); err != nil {
		msg := log.Info()
		if !errors.Is(err, http.ErrServerClosed) {
			msg.Err(err)
		}
		msg.Msg("server closed")
	}

	return nil
}

func handleBase(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "hello")
}

func (a *Agent) Stop() error {
	return nil
}

func New(opts ...Option) *Agent {
	a := Agent{
		Timeout: DefaultTimeout,
	}
	for _, opt := range opts {
		opt(&a)
	}
	return &a
}
