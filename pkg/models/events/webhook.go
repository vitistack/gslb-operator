package events

import "github.com/vitistack/gslb-operator/pkg/events"

type Webhook struct {
	ID           *string        `json:"id,omitempty"`
	URL          *string        `json:"url,omitempty"`
	Options      WebhookOptions `json:"options"`
	Subscription Subscription   `json:"subscription"`
}

type WebhookOptions struct {
	SecretHeader *string `json:"secretHeader,omitempty"`
	Secret       *string `json:"secret"`
	Format       string  `json:"format"`
}

type Subscription struct {
	Events []events.EventType `json:"events"`
	*events.Selector
}

func (w *Webhook) Apply(dispatcher events.EventHandler) {
	for _, event := range w.Subscription.Events {
		filters := make([]events.EventFilter, 0)
		if w.Subscription.Selector != nil {
			filters = append(filters, w.Subscription.Matches)
		}

		events.On(event, dispatcher, filters...)
	}
}
