package algorithm

import "errors"

type Trainer interface {
	Train(previousState []byte, data []byte) ([]byte, error)
}

type Predictor interface {
	Predict(state []byte, input []byte) ([]byte, error)
}

type Algorithm interface {
	Trainer
	Predictor
}

type Factory func() Algorithm

var (
	ErrUnknownAlgorithm  = errors.New("unknown algorithm")
	ErrInvalidDefinition = errors.New("invalid algorithm definition")
)

type Info struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Definition struct {
	ID      string
	Name    string
	Factory Factory
}

type Registry interface {
	New(id string) (Algorithm, error)
	Has(id string) bool
	List() []Info
}

type factoryRegistry struct {
	definitions map[string]Definition
	info        []Info
}

func NewRegistry(definitions ...Definition) (Registry, error) {
	registry := &factoryRegistry{
		definitions: make(map[string]Definition, len(definitions)),
		info:        make([]Info, 0, len(definitions)),
	}

	for _, definition := range definitions {
		if definition.ID == "" || definition.Name == "" || definition.Factory == nil {
			return nil, ErrInvalidDefinition
		}
		if _, exists := registry.definitions[definition.ID]; exists {
			return nil, ErrInvalidDefinition
		}
		registry.definitions[definition.ID] = definition
		registry.info = append(registry.info, Info{
			ID:   definition.ID,
			Name: definition.Name,
		})
	}

	return registry, nil
}

func (r *factoryRegistry) New(id string) (Algorithm, error) {
	definition, ok := r.definitions[id]
	if !ok {
		return nil, ErrUnknownAlgorithm
	}

	instance := definition.Factory()
	if instance == nil {
		return nil, ErrUnknownAlgorithm
	}
	return instance, nil
}

func (r *factoryRegistry) Has(id string) bool {
	_, ok := r.definitions[id]
	return ok
}

func (r *factoryRegistry) List() []Info {
	return append([]Info(nil), r.info...)
}
