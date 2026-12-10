package webhooks_broker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/vitistack/gslb-operator/internal/config"
	model "github.com/vitistack/gslb-operator/pkg/models/events"
	"github.com/vitistack/gslb-operator/internal/repositories/webhooks"
	"github.com/vitistack/gslb-operator/pkg/bslog"
	"github.com/vitistack/gslb-operator/pkg/events"
	"github.com/vitistack/gslb-operator/pkg/mq"
	"github.com/vitistack/gslb-operator/pkg/mq/rabbitmq"
	"github.com/vitistack/gslb-operator/pkg/persistence"
)

type WebhooksBroker struct {
	client mq.MessageBroker[model.Webhook]
	repo   *webhooks.WebHooksRepo
}

func Init(ctx context.Context, store persistence.Store[model.Webhook]) {
	if config.Webhooks().Enabled() {
		New(ctx, store).Subscribe(ctx)
	}
}

func New(ctx context.Context, store persistence.Store[model.Webhook]) *WebhooksBroker {
	mqCfg := config.MQ()
	var amqpUrlPrefix string

	switch config.Server().Environment() {
	case "local", "LOCAL":
		amqpUrlPrefix = "amqp://"
	default:
		amqpUrlPrefix = "amqps://"
	}

	broker := &WebhooksBroker{
		repo: webhooks.NewWebHooksRepo(store),
		client: rabbitmq.New(
			ctx,
			fmt.Sprintf(
				"%s%s:%s@%s",
				amqpUrlPrefix,
				mqCfg.User(),
				mqCfg.Pass(),
				mqCfg.Endpoint(),
			),
			rabbitmq.WithExchange[model.Webhook]("ex.gslb.webhooks-registration"),
			rabbitmq.WithQueue[model.Webhook](fmt.Sprintf("q.gslb.webhooks-registration.%s", config.GSLB().Site())),
			rabbitmq.WithFanout[model.Webhook](),
			rabbitmq.WithConsumerTag[model.Webhook](fmt.Sprintf("gslb-operator-%s", config.GSLB().Site())),
			//rabbitmq.WithRetryConnectionBackOff[model.Webhook](time.Second*10),
		),
	}
	webhooks, finish := broker.repo.ReadAll()
	for webhook := range webhooks.Filter(func(wh model.Webhook) bool { return wh.ID != "" }) {
		if err := Dispatch(webhook); err != nil {
			bslog.Error(
				"failed to dispatch stored webhook",
				slog.String("webhook_id", webhook.ID),
				slog.String("reason", err.Error()),
			)
		}
	}

	if err := finish(); err != nil {
		bslog.Error("failed read webhooks", slog.String("reason", err.Error()))
		return broker
	}

	return broker
}

func (w *WebhooksBroker) Subscribe(ctx context.Context) {
	go func() {
		const retryDelay = time.Second * 5

		for {
			err := w.client.Subscribe(ctx, w.handle)
			if err == nil {
				select {
				case <-ctx.Done():
					return
				default:
					bslog.Error("webhooks subscription stopped unexpectedly")
				}
			} else {
				select {
				case <-ctx.Done():
					return
				default:
					bslog.Error("webhooks subscription failed", slog.String("reason", err.Error()))
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(retryDelay):
			}
		}
	}()
}

// handler function for webhooks registration
func (w *WebhooksBroker) handle(ctx context.Context, wh model.Webhook) error {
	bslog.Debug("received webhook new webhook", slog.Any("webhook", wh))

	err := Dispatch(wh)
	if err != nil {
		err := fmt.Errorf("failed to dispatch webhook: %w", err)
		bslog.Error("failed to process new webhooks registration", slog.String("reason", err.Error()))
		return err
	}

	err = w.repo.Create(wh)
	if err != nil {
		err := fmt.Errorf("failed to store webhook: %w", err)
		bslog.Error("failed to process new webhooks registration", slog.String("reason", err.Error()))

		// remove all registered event handlers for the webhook
		events.RemoveAll(wh.ID)
		return err
	}

	return nil
}
