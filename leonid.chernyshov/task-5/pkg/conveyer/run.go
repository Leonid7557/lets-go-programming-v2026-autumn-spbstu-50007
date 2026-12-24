package conveyer

import (
	"context"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.running {
		c.mu.Unlock()

		return errAlreadyRunning
	}

	c.running = true
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, 1)

	var group sync.WaitGroup

	for _, worker := range c.workers {
		group.Add(1)

		go func(fn func(context.Context) error) {
			defer group.Done()

			if err := fn(runCtx); err != nil {
				select {
				case failures <- err:
					cancel()
				default:
				}
			}
		}(worker)
	}

	<-runCtx.Done()

	close(c.stopCh)

	group.Wait()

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
