package events

import (
	"github.com/vitistack/gslb-operator/pkg/events"
)

// GSLB event types
const (
	EventTypeGSLB events.EventType = "gslb"

	EventTypeGSLBService                   events.EventType = "gslb:service"
	EventTypeGSLBServiceUp                 events.EventType = "gslb:service:up"
	EventTypeGSLBServiceDown               events.EventType = "gslb:service:down"
	EventTypeGSLBServiceFailover           events.EventType = "gslb:service:failover"
	EventTypeGSLBServiceMember             events.EventType = "gslb:service:member"
	EventTypeGSLBServiceMemberHealthChange events.EventType = "gslb:service:member:healthchange"
	EventTypeGSLBServiceMemberAdd          events.EventType = "gslb:service:member:add"
	EventTypeGSLBServiceMemberRemove       events.EventType = "gslb:service:member:remove"

	EventTypeGSLBConfig       events.EventType = "gslb:config"
	EventTypeGSLBConfigCreate events.EventType = "gslb:config:create"
	EventTypeGSLBConfigUpdate events.EventType = "gslb:config:update"
	EventTypeGSLBConfigDelete events.EventType = "gslb:config:delete"
)

// DNSDIST event types
const (
	EventTypeDNSDIST events.EventType = "dnsdist"

	EventTypeDNSDISTSpoof             events.EventType = "dnsdist:spoof"
	EventTypeDNSDISTSpoofCreateFailed events.EventType = "dnsdist:spoof:create_failed"
	EventTypeDNSDISTSpoofDeleteFailed events.EventType = "dnsdist:spoof:delete_failed"

	EventTypeDNSDISTSync           events.EventType = "dnsdist:sync"
	EventTypeDNSDISTSyncFailed     events.EventType = "dnsdist:sync:failed"
	EventTypeDNSDISTSyncOutOfSync  events.EventType = "dnsdist:sync:out-of-sync"
	EventTypeDNSDISTSyncReconciled events.EventType = "dnsdist:sync:reconciled"

	EventTypeDNSDISTServer     events.EventType = "dnsdist:server"
	EventTypeDNSDISTServerDown events.EventType = "dnsdist:server:down"
	EventTypeDNSDISTServerUp   events.EventType = "dnsdist:server:up"
)

// DNS - specific event types
const (
	EventTypeDNS events.EventType = "dns"

	EventTypeDNSZoneTransfer       events.EventType = "dns:zonetransfer"
	EventTypeDNSZoneTransferError  events.EventType = "dns:zonetransfer:error"
	EventTypeDNSZoneTransferFailed events.EventType = "dns:zonetransfer:failed"
)

const (
	EventTypeMQ               events.EventType = "mq"
	EventTypeMQConnection     events.EventType = "mq:connection"
	EventTypeMQConnectionUp   events.EventType = "mq:connection:up"
	EventTypeMQConnectionDown events.EventType = "mq:connection:down"
)
