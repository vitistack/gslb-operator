package notifications

import (
	"log/slog"

	model "github.com/vitistack/gslb-operator/pkg/models/events"
	"github.com/vitistack/gslb-operator/pkg/bslog"
	"github.com/vitistack/gslb-operator/pkg/events"
)

type MockNotifier struct{}

func (m *MockNotifier) Publish(e *events.Event, wh model.Webhook) error {
	bslog.Info("received event", slog.Any("event", e))
	return nil
}
