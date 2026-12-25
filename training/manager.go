package training

import (
	"errors"
	"time"

	"github.com/AndreyBeloborodov/textlab/algorithm"
)

var (
	ErrTrainingInProgress   = errors.New("training is already in progress")
	ErrAlgorithmUnavailable = errors.New("algorithm factory is not configured")
)

type Manager interface {
	Submit(trainingID int, algorithmID string, data []byte) error
}

type submitRequest struct {
	trainingID  int
	algorithmID string
	data        []byte
	result      chan error
}

type trainingResult struct {
	trainingID int
	state      []byte
	err        error
}

type manager struct {
	repo       Repository
	algorithms algorithm.Registry
	store      algorithm.Store

	submitCh chan submitRequest
	resultCh chan trainingResult
}

func NewManager(
	repo Repository,
	algorithms algorithm.Registry,
	store algorithm.Store,
) Manager {
	m := &manager{
		repo:       repo,
		algorithms: algorithms,
		store:      store,
		submitCh:   make(chan submitRequest),
		resultCh:   make(chan trainingResult),
	}

	go m.run()

	return m

}

func (m *manager) Submit(trainingID int, algorithmID string, data []byte) error {
	result := make(chan error, 1)

	m.submitCh <- submitRequest{
		trainingID:  trainingID,
		algorithmID: algorithmID,
		data:        append([]byte(nil), data...),
		result:      result,
	}

	return <-result
}

func (m *manager) run() {
	// Карта доступна только управляющей горутине.
	// Ключ — ID модели, значение — ID выполняющейся задачи обучения.
	active := make(map[int]int)

	for {
		select {
		case request := <-m.submitCh:
			m.handleSubmit(request, active)

		case result := <-m.resultCh:
			m.handleResult(result, active)
		}
	}
}

func (m *manager) handleSubmit(
	request submitRequest,
	active map[int]int,
) {
	t, err := m.repo.Get(request.trainingID)
	if err != nil {
		request.result <- err
		return
	}

	if _, exists := active[t.ModelID]; exists {
		request.result <- ErrTrainingInProgress
		return
	}

	if m.algorithms == nil || m.store == nil {
		request.result <- ErrAlgorithmUnavailable
		return
	}

	alg, err := m.algorithms.New(request.algorithmID)
	if err != nil {
		request.result <- err
		return
	}

	previousState, err := m.store.Get(algorithm.ModelKey(t.ModelID))
	if errors.Is(err, algorithm.ErrNotFound) {
		previousState = nil
	} else if err != nil {
		request.result <- err
		return
	}

	t.Status = StatusRunning
	t.Error = ""

	if err := m.repo.Update(t); err != nil {
		request.result <- err
		return
	}

	active[t.ModelID] = t.ID

	// Подтверждаем принятие задачи до запуска обучения.
	request.result <- nil

	go func() {
		state, err := alg.Train(previousState, request.data)

		m.resultCh <- trainingResult{
			trainingID: t.ID,
			state:      state,
			err:        err,
		}
	}()

}

func (m *manager) handleResult(
	result trainingResult,
	active map[int]int,
) {
	t, err := m.repo.Get(result.trainingID)
	if err != nil {
		return
	}

	if result.err != nil {
		t.Status = StatusFailed
		t.Error = result.err.Error()
	} else {
		// Сначала сохраняем обученное состояние.
		if err := m.store.Save(algorithm.ModelKey(t.ModelID), result.state); err != nil {
			t.Status = StatusFailed
			t.Error = err.Error()
		} else {
			t.Status = StatusCompleted
			t.Error = ""
			completedAt := time.Now().UTC()
			t.CompletedAt = &completedAt
		}
	}

	if err := m.repo.Update(t); err != nil {
		// При ошибке обновления задача может остаться в running.
		// Для production потребуется механизм повторов.
		return
	}

	if active[t.ModelID] == t.ID {
		delete(active, t.ModelID)
	}

}
