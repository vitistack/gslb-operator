package events

import (
	"time"

	"github.com/slack-go/slack"
	"github.com/vitistack/gslb-operator/pkg/events"
)

// dns:zonetransfer:failed
type DNSZoneTransferFailedEvent struct {
	Server            string        `json:"server"`
	Zone              string        `json:"zone"`
	Reason            string        `json:"reason"`
	RecordsReceived   int           `json:"recordsReceived"`
	EnvelopesRecieved int           `json:"envelopesReceived"`
	Duration          time.Duration `json:"duration"`
}

func (e DNSZoneTransferFailedEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelZone, e.Zone)
}

func (e DNSZoneTransferFailedEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks()
}

// dns:zonetransfer:error
type DNSZoneTransferErrorEvent struct {
	Server    string `json:"server"`
	Zone      string `json:"zone"`
	Record    string `json:"record"`
	ServiceID string `json:"serviceId"`
	Reason    string `json:"reason"`
}

func (e DNSZoneTransferErrorEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelZone, e.Zone)
}

func (e DNSZoneTransferErrorEvent) SlackValue() slack.MsgOption {
	return slack.MsgOptionBlocks()
}
