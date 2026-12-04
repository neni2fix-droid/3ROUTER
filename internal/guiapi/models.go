package guiapi

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/nenifix/opentrinity/internal/routingconfig"
)

// ModelView is one registered model row.
type ModelView struct {
	ID         int64  `json:"id"`
	ProviderID int64  `json:"providerId"`
	ModelID    string `json:"modelId"`
	Label      string `json:"label"`
	Enabled    bool   `json:"enabled"`
}

// DeploymentView is one A/B/C slot assignment.
type DeploymentView struct {
	Slot       string `json:"slot"`
	ModelID    int64  `json:"modelId"`
	ModelName  string `json:"modelName"`
	ProviderID int64  `json:"providerId"`
	Enabled    bool   `json:"enabled"`
}

// ListModels returns every registered model.
func (a *API) ListModels() ([]ModelView, error) {
	store, err := a.openStore()
	if err != nil {
		return nil, err
	}
	defer store.Close()
	models, err := store.ListModels()
	if err != nil {
		return nil, err
	}
	out := make([]ModelView, 0, len(models))
	for _, m := range models {
		out = append(out, ModelView{
			ID:         m.ID,
			ProviderID: m.ProviderID,
			ModelID:    m.ModelID,
			Label:      m.Label,
			Enabled:    m.Enabled,
		})
	}
	return out, nil
}

// AddModel registers a model against a provider.
func (a *API) AddModel(providerID int64, modelID, label string) (ModelView, error) {
	if providerID <= 0 {
		return ModelView{}, errors.New("invalid provider id")
	}
	modelID = strings.TrimSpace(modelID)
	if err := routingconfig.ValidateModelID(modelID); err != nil {
		return ModelView{}, fmt.Errorf("invalid model id: %w", err)
	}
	store, err := a.openStore()
	if err != nil {
		return ModelView{}, err
	}
	defer store.Close()
	id, err := store.AddModel(providerID, modelID, strings.TrimSpace(label))
	if err != nil {
		return ModelView{}, err
	}
	return ModelView{ID: id, ProviderID: providerID, ModelID: modelID, Enabled: true}, nil
}

// SetModelEnabled toggles a model.
func (a *API) SetModelEnabled(id int64, enabled bool) error {
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	return store.SetModelEnabled(id, enabled)
}

// DeleteModel removes a model registration.
func (a *API) DeleteModel(id int64) error {
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	return store.DeleteModel(id)
}

// ListDeployments returns the A/B/C slot assignments in slot order.
func (a *API) ListDeployments() ([]DeploymentView, error) {
	store, err := a.openStore()
	if err != nil {
		return nil, err
	}
	defer store.Close()
	deps, err := store.ListDeployments()
	if err != nil {
		return nil, err
	}
	out := make([]DeploymentView, 0, len(deps))
	for _, d := range deps {
		out = append(out, DeploymentView{
			Slot:       d.Slot,
			ModelID:    d.ModelID,
			ModelName:  d.ModelName,
			ProviderID: d.ProviderID,
			Enabled:    d.Enabled,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out, nil
}

// SetDeployment assigns a model to slot A, B or C.
func (a *API) SetDeployment(slot string, modelID int64, enabled bool) error {
	slot = strings.ToUpper(strings.TrimSpace(slot))
	if slot != "A" && slot != "B" && slot != "C" {
		return errors.New("slot must be A, B or C")
	}
	if modelID <= 0 {
		return errors.New("invalid model id")
	}
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	return store.SetDeployment(slot, modelID, enabled)
}

// SetDeploymentEnabled toggles a slot without changing its model.
func (a *API) SetDeploymentEnabled(slot string, enabled bool) error {
	slot = strings.ToUpper(strings.TrimSpace(slot))
	if slot != "A" && slot != "B" && slot != "C" {
		return errors.New("slot must be A, B or C")
	}
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	return store.SetDeploymentEnabled(slot, enabled)
}
