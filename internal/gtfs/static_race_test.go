package gtfs

import (
    "errors"
    "io"
    "log/slog"
    "sync"
    "testing"
)

func TestLogStaticUpdateErrorConcurrentSetGtfsURL(t *testing.T) {
    manager := &Manager{}
    logger := slog.New(slog.NewTextHandler(io.Discard, nil))
    start := make(chan struct{})
    var wg sync.WaitGroup
    const iterations = 10000

    wg.Add(2)
    go func() {
        defer wg.Done()
        <-start

        for i := 0; i < iterations; i++ {
            manager.SetGtfsURL("https://example.com/feed.zip")
        }
    }()

    go func() {
        defer wg.Done()
        <-start
        for i := 0; i < iterations; i++ {
            manager.logStaticUpdateError(logger, errors.New("reload failed"))
        }
    }()

    close(start)
    wg.Wait()
}