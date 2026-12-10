package webhooks

import (
	model "github.com/vitistack/gslb-operator/pkg/models/events"
	"github.com/vitistack/gslb-operator/pkg/iter"
	"github.com/vitistack/gslb-operator/pkg/persistence"
)

type WebHooksRepo struct {
	store persistence.Store[model.Webhook]
}

func NewWebHooksRepo(store persistence.Store[model.Webhook]) *WebHooksRepo {
	return &WebHooksRepo{
		store: store,
	}
}

func (wr *WebHooksRepo) Create(new model.Webhook) error {
	return wr.store.Save(new.ID, new)
}

func (wr *WebHooksRepo) Read(id string) (model.Webhook, error) {
	return wr.store.Load(id)
}

func (wr *WebHooksRepo) ReadAll() (iter.Iterator[model.Webhook], func() error) {
	iterator, finish := wr.store.LoadAll()
	return iter.Iterator[model.Webhook](iterator), finish
}

func (wr *WebHooksRepo) Update(id string, new model.Webhook) error {
	return wr.store.Save(id, new)
}

func (wr *WebHooksRepo) Delete(id string) error {
	return wr.store.Delete(id)
}
