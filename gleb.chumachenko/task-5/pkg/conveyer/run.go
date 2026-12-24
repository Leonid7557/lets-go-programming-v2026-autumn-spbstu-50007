package conveyer

import (
	"context"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, 1)

	var workers sync.WaitGroup

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(runCtx); err != nil {
				select {
				case failures <- err:
					cancel()
				default:
				}
			}
		}()
	}

	<-runCtx.Done()

	close(c.stopping)

	workers.Wait()

	c.sendMu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.sendMu.Unlock()

	select {
	case err := <-failures:
		return err
	default:
		return nil
	}
}
