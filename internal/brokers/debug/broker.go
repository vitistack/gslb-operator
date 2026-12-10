package debug_broker

import (
	"log/slog"

	model "github.com/vitistack/gslb-operator/pkg/models/events"
	"github.com/vitistack/gslb-operator/internal/model/events/notifications"
	"github.com/vitistack/gslb-operator/pkg/bslog"
	"github.com/vitistack/gslb-operator/pkg/events"
)

type EventLogger struct {
	notifier notifications.Notifier
}

func New() *EventLogger {
	return &EventLogger{notifier: &notifications.MockNotifier{}}
}

func Init() {
	logger := New()
	events.On(model.EventTypeDNS, logger)
	events.On(model.EventTypeDNSDIST, logger)
	events.On(model.EventTypeGSLB, logger)
}

func (l *EventLogger) Handle(e *events.Event) {
	if err := l.notifier.Publish(e, model.Webhook{}); err != nil {
		bslog.Error("failed to log event", slog.String("reason", err.Error()))
	}
}

func (l *EventLogger) GetID() string {
	return "debug:event-logger"
}
