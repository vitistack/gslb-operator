package events

import (
	"time"

	"github.com/slack-go/slack"
)

type DNSZoneTransferFailedEvent struct {
	Zone              string        `json:"zone"`
	Server            string        `json:"server"`
	TransferID        string        `json:"transferId"`
	Stage             string        `json:"stage"`  // "initiate" | "receive" | "timeout"
	Reason            string        `json:"reason"` // err.Error()
	EnvelopesReceived int           `json:"envelopesReceived"`
	RecordsReceived   int           `json:"recordsReceived"`
	Duration          time.Duration `json:"duration"`
}

func (e DNSZoneTransferFailedEvent) SlackValue() slack.MsgOption {
	return nil
}

type DNSZoneTransferErrorEvent struct {
	Zone      string `json:"zone"`
	Server    string `json:"server"`
	ServiceID string `json:"serviceId"` // `name` in configRecordExist
	Record    string `json:"record"`    // recordName that answered directly
	MemberOf  string `json:"memberOf,omitempty"`
	Reason    string `json:"reason"` // e.g. "record missing from AXFR but present on direct query"
}

func (e DNSZoneTransferErrorEvent) SlackValue() slack.MsgOption {
	return nil
}
