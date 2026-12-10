package webhooks_broker

import (
	"fmt"
	"log/slog"

	"github.com/vitistack/gslb-operator/internal/model/events/notifications"
	"github.com/vitistack/gslb-operator/pkg/bslog"
	"github.com/vitistack/gslb-operator/pkg/events"
	model "github.com/vitistack/gslb-operator/pkg/models/events"
)

type Dispatcher struct {
	webhook  model.Webhook
	notifier notifications.Notifier
}

func (d *Dispatcher) Handle(e *events.Event) {
	err := d.notifier.Publish(e, d.webhook)
	if err != nil {
		bslog.Error("failed to handle event",
			slog.String("reason", err.Error()),
			slog.Any("event", e),
		)
	}
}

func (d *Dispatcher) GetID() string {
	return d.webhook.ID
}

func Dispatch(wh model.Webhook) error {
	// remove old references for the webhook
	// re-registration replaces old version
	events.RemoveAll(wh.ID)
	notifier, err := notifications.NewNotifier(wh.Options.Format)
	if err != nil {
		return fmt.Errorf("could not create webhooks notifier: %w", err)
	}
	dispatcher := &Dispatcher{
		webhook:  wh,
		notifier: notifier,
	}

	wh.Apply(dispatcher)
	bslog.Info("new webhook registered", slog.Any("webhook", wh))

	return nil
}
