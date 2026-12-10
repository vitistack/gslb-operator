package events

import (
	"github.com/slack-go/slack"
	"github.com/vitistack/gslb-operator/pkg/events"
)

type MQConnectionDownEvent struct {
	Server string `json:"server"`
	Reason string `json:"reason"`
}

func (e MQConnectionDownEvent) Labels() events.Labels {
	return events.Labels{}
}

func (e MQConnectionDownEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks()
}

type MQConnectionUpEvent struct {
	Server   string   `json:"server"`
	Topology []string `json:"topology"`
}

func (e MQConnectionUpEvent) Labels() events.Labels {
	return events.Labels{}
}

func (e MQConnectionUpEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks()
}
