package training

import (
    "encoding/json"
    "errors"
    "io"
    "net/http"
    "path/filepath"
    "strconv"
    "strings"
    "unicode/utf8"
    
    "github.com/AndreyBeloborodov/textlab/auth"
)

const maxTrainingFileSize = 10 << 20 // 10 MiB

type Handler struct {
    service Service
}

func NewHandler(service Service) *Handler {
    return &Handler{service: service}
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
    r.Body = http.MaxBytesReader(w, r.Body, maxTrainingFileSize+(1<<20))
    
    if err := r.ParseMultipartForm(maxTrainingFileSize); err != nil {
    	var maxBytesError *http.MaxBytesError
    
    	if errors.As(err, &maxBytesError) {
    		http.Error(w, "request or file is too large", http.StatusRequestEntityTooLarge)
    		return
    	}
    
    	http.Error(w, "invalid multipart form", http.StatusBadRequest)
    	return
    }
    
    file, header, err := r.FormFile("file")
    if err != nil {
    	http.Error(w, "file field is required", http.StatusBadRequest)
    	return
    }
    defer file.Close()
    
    if filepath.Ext(header.Filename) != ".txt" &&
    	filepath.Ext(header.Filename) != ".TXT" {
    	http.Error(w, "only .txt files are supported", http.StatusBadRequest)
    	return
    }
    
    if header.Size > maxTrainingFileSize {
    	http.Error(w, "file is too large (maximum 10 MiB)", http.StatusRequestEntityTooLarge)
    	return
    }
    
    content, err := io.ReadAll(io.LimitReader(file, maxTrainingFileSize+1))
    if err != nil {
    	http.Error(w, "failed to read file", http.StatusBadRequest)
    	return
    }
    
    if len(content) > maxTrainingFileSize {
    	http.Error(w, "file is too large (maximum 10 MiB)", http.StatusRequestEntityTooLarge)
    	return
    }
    
    if !utf8.Valid(content) {
    	http.Error(w, "file must use UTF-8 encoding", http.StatusBadRequest)
    	return
    }
    
    text := string(content)
    if strings.TrimSpace(text) == "" {
    	http.Error(w, ErrEmptyText.Error(), http.StatusBadRequest)
    	return
    }
    
    h.startTraining(w, ownerID, modelID, text)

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

func writeJSON(w http.ResponseWriter, status int, value any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    
    _ = json.NewEncoder(w).Encode(value)

}
