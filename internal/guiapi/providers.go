package guiapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/nenifix/opentrinity/internal/routingconfig"
	"github.com/nenifix/opentrinity/internal/secrets"
)

// ProviderView is one configured provider row.
type ProviderView struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	APIBase string `json:"apiBase"`
	Kind    string `json:"kind"`
	Enabled bool   `json:"enabled"`
	Keys    int    `json:"keys"`
}

// CredentialView is one stored provider credential. The secret itself is
// never part of this record.
type CredentialView struct {
	ID         int64  `json:"id"`
	ProviderID int64  `json:"providerId"`
	Label      string `json:"label"`
	SecretRef  string `json:"secretRef"`
	Enabled    bool   `json:"enabled"`
}

// ListProviders returns every provider with its credential count.
func (a *API) ListProviders() ([]ProviderView, error) {
	store, err := a.openStore()
	if err != nil {
		return nil, err
	}
	defer store.Close()
	providers, err := store.ListProviders()
	if err != nil {
		return nil, err
	}
	creds, err := store.ListCredentials()
	if err != nil {
		return nil, err
	}
	counts := map[int64]int{}
	for _, c := range creds {
		counts[c.ProviderID]++
	}
	out := make([]ProviderView, 0, len(providers))
	for _, p := range providers {
		out = append(out, ProviderView{
			ID:      p.ID,
			Name:    p.Name,
			APIBase: p.APIBase,
			Kind:    p.Kind,
			Enabled: p.Enabled,
			Keys:    counts[p.ID],
		})
	}
	return out, nil
}

// AddProvider registers a provider endpoint.
func (a *API) AddProvider(name, apiBase, kind string) (ProviderView, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return ProviderView{}, errors.New("provider name is required")
	}
	if err := routingconfig.ValidateAPIBase(apiBase); err != nil {
		return ProviderView{}, fmt.Errorf("invalid API base: %w", err)
	}
	if strings.TrimSpace(kind) == "" {
		kind = "openai-compatible"
	}
	if err := routingconfig.ValidateKind(kind); err != nil {
		return ProviderView{}, fmt.Errorf("invalid kind: %w", err)
	}
	store, err := a.openStore()
	if err != nil {
		return ProviderView{}, err
	}
	defer store.Close()
	id, err := store.AddProvider(name, apiBase, kind)
	if err != nil {
		return ProviderView{}, err
	}
	return ProviderView{ID: id, Name: name, APIBase: apiBase, Kind: kind, Enabled: true}, nil
}

// SetProviderEnabled toggles a provider.
func (a *API) SetProviderEnabled(id int64, enabled bool) error {
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	return store.SetProviderEnabled(id, enabled)
}

// DeleteProvider removes a provider and the secrets it owns.
func (a *API) DeleteProvider(id int64) error {
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	if creds, err := store.ListCredentials(); err == nil {
		for _, c := range creds {
			if c.ProviderID == id {
				_ = secrets.Delete(secrets.CredentialTarget(c.SecretRef))
			}
		}
	}
	return store.DeleteProvider(id)
}

// ListCredentials returns every stored credential reference.
func (a *API) ListCredentials() ([]CredentialView, error) {
	store, err := a.openStore()
	if err != nil {
		return nil, err
	}
	defer store.Close()
	creds, err := store.ListCredentials()
	if err != nil {
		return nil, err
	}
	out := make([]CredentialView, 0, len(creds))
	for _, c := range creds {
		out = append(out, CredentialView{
			ID:         c.ID,
			ProviderID: c.ProviderID,
			Label:      c.Label,
			SecretRef:  c.SecretRef,
			Enabled:    c.Enabled,
		})
	}
	return out, nil
}

// SaveCredential stores a provider secret in Windows Credential Manager and
// records only the reference in the local database.
func (a *API) SaveCredential(providerID int64, label, secret string) (CredentialView, error) {
	if providerID <= 0 {
		return CredentialView{}, errors.New("invalid provider id")
	}
	label = strings.TrimSpace(label)
	if label == "" {
		label = "primary"
	}
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return CredentialView{}, errors.New("secret cannot be empty")
	}
	ref, err := newSecretRef(providerID)
	if err != nil {
		return CredentialView{}, err
	}
	target := secrets.CredentialTarget(ref)
	if err := secrets.Set(target, secret); err != nil {
		return CredentialView{}, err
	}
	store, err := a.openStore()
	if err != nil {
		_ = secrets.Delete(target)
		return CredentialView{}, err
	}
	defer store.Close()
	id, err := store.AddCredential(providerID, label, ref)
	if err != nil {
		_ = secrets.Delete(target)
		return CredentialView{}, err
	}
	return CredentialView{
		ID:         id,
		ProviderID: providerID,
		Label:      label,
		SecretRef:  ref,
		Enabled:    true,
	}, nil
}

// DeleteCredential removes a credential and its secret.
func (a *API) DeleteCredential(id int64) error {
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	c, err := store.GetCredential(id)
	if err == nil {
		_ = secrets.Delete(secrets.CredentialTarget(c.SecretRef))
	}
	return store.DeleteCredential(id)
}

func newSecretRef(providerID int64) (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("OT_P%d_%s_KEY", providerID, strings.ToUpper(hex.EncodeToString(b))), nil
}
