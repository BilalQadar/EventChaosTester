package emitter

import (
	"time"

	"event-chaos-tester/internal/config"
	"event-chaos-tester/internal/generator"
	"event-chaos-tester/internal/transport"
)

// Emit sends all events through the transport, respecting the emit mode.
// immediate: all events sent as fast as possible.
// interval:  waitMs pause between each event.
func Emit(events []generator.Event, cfg config.EmitConfig, t transport.Transport) error {
	for i, e := range events {
		if err := t.Send(e); err != nil {
			return err
		}
		if cfg.Mode == "interval" && i < len(events)-1 {
			time.Sleep(time.Duration(cfg.WaitMs) * time.Millisecond)
		}
	}
	return nil
}
