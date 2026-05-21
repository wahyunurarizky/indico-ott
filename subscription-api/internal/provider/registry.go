package provider

import (
	"fmt"
	"strings"

	"github.com/yourname/subscription-api/config"
)

// Registry holds all registered providers.
type Registry struct {
	providers map[string]Provider
}

// NewRegistry initializes and registers all providers.
// To add a new provider: instantiate it here and call Register().
func NewRegistry(cfg *config.Config) *Registry {
	r := &Registry{providers: make(map[string]Provider)}

	r.Register(NewNetplayProvider(cfg))
	r.Register(NewDisneyplayProvider(cfg))

	return r
}

func (r *Registry) Register(p Provider) {
	key := strings.ToUpper(p.Info().Name)
	r.providers[key] = p
}

func (r *Registry) Get(name string) (Provider, error) {
	p, ok := r.providers[strings.ToUpper(name)]
	if !ok {
		return nil, fmt.Errorf("provider %q not found", name)
	}
	return p, nil
}

func (r *Registry) All() []ProviderInfo {
	infos := make([]ProviderInfo, 0, len(r.providers))
	for _, p := range r.providers {
		infos = append(infos, p.Info())
	}
	return infos
}
