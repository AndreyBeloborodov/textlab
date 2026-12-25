package training

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/AndreyBeloborodov/textlab/auth"
	"github.com/AndreyBeloborodov/textlab/files"
)

type Handler struct {
	service       Service
	fileValidator files.Validator
}

func NewHandler(service Service, fileValidator files.Validator) *Handler {
	return &Handler{service: service, fileValidator: fileValidator}
}

func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	modelID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || modelID <= 0 {
		http.Error(w, "invalid model id", http.StatusBadRequest)
		return
	}

	var request struct {
		Text string `json:"text"`
	}

	if err = json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	h.startTraining(w, ownerID, modelID, request.Text)

}

func (h *Handler) StartFromFile(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	modelID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || modelID <= 0 {
		http.Error(w, "invalid model id", http.StatusBadRequest)
		return
	}

	// Ограничиваем размер всего HTTP-запроса, включая multipart-заголовки.
	if r.ContentLength > files.MaxUploadSize+(1<<20) {
		writeFileTooLarge(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, files.MaxUploadSize+(1<<20))

	if err := r.ParseMultipartForm(files.MaxUploadSize); err != nil {
		var maxBytesError *http.MaxBytesError

		if errors.As(err, &maxBytesError) {
			writeFileTooLarge(w)
			return
		}

		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file field is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	upload, err := h.fileValidator.Read(header.Filename, file)
	if err != nil {
		switch {
		case errors.Is(err, files.ErrTooLarge):
			writeFileTooLarge(w)
		case errors.Is(err, files.ErrInvalidName):
			http.Error(w, "only .txt files are supported", http.StatusBadRequest)
		case errors.Is(err, files.ErrInvalidUTF8):
			http.Error(w, "file must use UTF-8 encoding", http.StatusBadRequest)
		case errors.Is(err, files.ErrEmpty):
			http.Error(w, ErrEmptyText.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "failed to read file", http.StatusBadRequest)
		}
		return
	}

	h.startTraining(w, ownerID, modelID, upload.Content)

}

func writeFileTooLarge(w http.ResponseWriter) {
	w.Header().Set("Connection", "close")
	http.Error(w, "file is too large; maximum size is 10 MiB", http.StatusRequestEntityTooLarge)
}

func (h *Handler) startTraining(
	w http.ResponseWriter,
	ownerID, modelID int,
	text string,
) {
	t, err := h.service.Start(ownerID, modelID, text)
	if err != nil {
		switch {
		case errors.Is(err, ErrModelNotFound):
			http.Error(w, "model not found", http.StatusNotFound)
		case errors.Is(err, ErrEmptyText):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, ErrTrainingInProgress):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			http.Error(w, "failed to start training", http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusAccepted, t)
}

func (h *Handler) GetStatus(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	trainingID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || trainingID <= 0 {
		http.Error(w, "invalid training id", http.StatusBadRequest)
		return
	}

	t, err := h.service.GetStatus(ownerID, trainingID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "training not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to get training status", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, t)

}

func (h *Handler) GetHistory(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	modelID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || modelID <= 0 {
		http.Error(w, "invalid model id", http.StatusBadRequest)
		return
	}

	history, err := h.service.GetHistory(ownerID, modelID)
	if err != nil {
		if errors.Is(err, ErrModelNotFound) {
			http.Error(w, "model not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to get training history", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, history)
}

func (h *Handler) GetSummaries(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	summaries, err := h.service.GetSummaries(ownerID)
	if err != nil {
		http.Error(w, "failed to get training summaries", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, summaries)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(value)

}
