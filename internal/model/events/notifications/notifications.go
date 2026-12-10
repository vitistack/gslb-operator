package notifications

import (
	"fmt"

	"github.com/vitistack/gslb-operator/internal/config"
	"github.com/vitistack/gslb-operator/pkg/events"
	model "github.com/vitistack/gslb-operator/pkg/models/events"
)

type Notifier interface {
	Publish(*events.Event, model.Webhook) error
}

func NewNotifier(format string) (Notifier, error) {
	if config.Webhooks().Enabled() {
		switch format {
		case "slack":
			if config.Webhooks().Notifications().Slack().Enabled() {
				return NewSlackNotifier(), nil
			}

			if config.DevMode() {
				return &MockNotifier{}, nil
			}
			return nil, fmt.Errorf("slack notifications are not enabled")

		default:
			return &MockNotifier{}, nil
		}
	}
	return nil, fmt.Errorf("webhooks not enabled")
}
