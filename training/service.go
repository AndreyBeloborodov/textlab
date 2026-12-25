package training

import (
	"errors"
	"strings"
	"time"

	"github.com/AndreyBeloborodov/textlab/models"
)

var (
	ErrModelNotFound = errors.New("model not found")
	ErrEmptyText     = errors.New("training text must not be empty")
)

type Service interface {
	Start(ownerID, modelID int, text string) (Training, error)
	GetStatus(ownerID, trainingID int) (Training, error)
	GetHistory(ownerID, modelID int) ([]Training, error)
	GetSummaries(ownerID int) ([]TrainingSummary, error)
}

type service struct {
	models  models.Service
	repo    Repository
	manager Manager
}

func NewService(
	modelService models.Service,
	repo Repository,
	manager Manager,
) Service {
	return &service{
		models:  modelService,
		repo:    repo,
		manager: manager,
	}
}

func (s *service) Start(
	ownerID, modelID int,
	text string,
) (Training, error) {
	if strings.TrimSpace(text) == "" {
		return Training{}, ErrEmptyText
	}

	model, err := s.models.Get(ownerID, modelID)
	if err != nil {
		return Training{}, ErrModelNotFound
	}

	t, err := s.repo.Create(Training{
		ModelID:    modelID,
		InputBytes: int64(len(text)),
		Status:     StatusPending,
		CreatedAt:  time.Now().UTC(),
	})
	if err != nil {
		return Training{}, err
	}

	if err := s.manager.Submit(t.ID, model.AlgorithmID, []byte(text)); err != nil {
		t.Status = StatusFailed
		t.Error = err.Error()

		if updateErr := s.repo.Update(t); updateErr != nil {
			return Training{}, updateErr
		}

		return t, err
	}

	// Менеджер уже обновил статус до running.
	// Перечитываем запись, чтобы вернуть актуальное состояние.
	return s.repo.Get(t.ID)
}

func (s *service) GetHistory(ownerID, modelID int) ([]Training, error) {
	if _, err := s.models.Get(ownerID, modelID); err != nil {
		return nil, ErrModelNotFound
	}

	records, err := s.repo.GetByModelID(modelID)
	if err != nil {
		return nil, err
	}

	history := make([]Training, 0, len(records))
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].Status == StatusCompleted {
			history = append(history, records[i])
		}
	}
	return history, nil
}

func (s *service) GetSummaries(ownerID int) ([]TrainingSummary, error) {
	ownedModels, err := s.models.GetAll(ownerID)
	if err != nil {
		return nil, err
	}

	modelIDs := make([]int, 0, len(ownedModels))
	for _, model := range ownedModels {
		modelIDs = append(modelIDs, model.ID)
	}

	totals, err := s.repo.GetSuccessfulInputBytes(modelIDs)
	if err != nil {
		return nil, err
	}

	summaries := make([]TrainingSummary, 0, len(ownedModels))
	for _, model := range ownedModels {
		summaries = append(summaries, TrainingSummary{
			ModelID:         model.ID,
			TotalInputBytes: totals[model.ID],
		})
	}
	return summaries, nil
}

func (s *service) GetStatus(
	ownerID, trainingID int,
) (Training, error) {
	t, err := s.repo.Get(trainingID)
	if err != nil {
		return Training{}, ErrNotFound
	}

	if _, err := s.models.Get(ownerID, t.ModelID); err != nil {
		// Не раскрываем существование чужих задач.
		return Training{}, ErrNotFound
	}

	return t, nil
}
