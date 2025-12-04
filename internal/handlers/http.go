package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"QnA-service/internal/logger"
	"QnA-service/internal/service"

	"github.com/gorilla/mux"
)

type HTTPHandler struct {
	service service.Service
	log     logger.Logger
	router  *mux.Router
}

func NewHTTPHandler(s service.Service, l logger.Logger) *HTTPHandler {
	r := mux.NewRouter()
	h := &HTTPHandler{service: s, log: l, router: r}

	r.HandleFunc("/questions/", h.listQuestions).Methods("GET")
	r.HandleFunc("/questions/", h.createQuestion).Methods("POST")
	r.HandleFunc("/questions/{id:[0-9]+}", h.getQuestion).Methods("GET")
	r.HandleFunc("/questions/{id:[0-9]+}", h.deleteQuestion).Methods("DELETE")

	r.HandleFunc("/questions/{id:[0-9]+}/answers/", h.createAnswer).Methods("POST")
	r.HandleFunc("/answers/{id:[0-9]+}", h.getAnswer).Methods("GET")
	r.HandleFunc("/answers/{id:[0-9]+}", h.deleteAnswer).Methods("DELETE")

	return h
}

func (h *HTTPHandler) Router() http.Handler { return h.router }

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func readBody(r *http.Request) ([]byte, error) {
	defer r.Body.Close()
	return io.ReadAll(r.Body)
}

func (h *HTTPHandler) listQuestions(w http.ResponseWriter, r *http.Request) {
	qs, err := h.service.ListQuestions(r.Context())
	if err != nil {
		h.log.Error("listQuestions failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusOK, qs)
}

func (h *HTTPHandler) createQuestion(w http.ResponseWriter, r *http.Request) {
	b, err := readBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad body"})
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(b, &req); err != nil || strings.TrimSpace(req.Text) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "text required"})
		return
	}
	q, err := h.service.CreateQuestion(r.Context(), req.Text)
	if err != nil {
		h.log.Error("createQuestion failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusCreated, q)
}

func (h *HTTPHandler) getQuestion(w http.ResponseWriter, r *http.Request) {
	idS := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idS)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	q, err := h.service.GetQuestion(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrQuestionNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		h.log.Error("getQuestion failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusOK, q)
}

func (h *HTTPHandler) deleteQuestion(w http.ResponseWriter, r *http.Request) {
	idS := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idS)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	if err := h.service.DeleteQuestion(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrQuestionNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		h.log.Error("deleteQuestion failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

func (h *HTTPHandler) createAnswer(w http.ResponseWriter, r *http.Request) {
	idS := mux.Vars(r)["id"]
	qid, err := strconv.Atoi(idS)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	b, err := readBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad body"})
		return
	}
	var req struct {
		UserID string `json:"user_id"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal(b, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	a, err := h.service.CreateAnswer(r.Context(), qid, req.UserID, req.Text)
	if err != nil {
		if errors.Is(err, service.ErrQuestionNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "question not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "text required"})
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *HTTPHandler) getAnswer(w http.ResponseWriter, r *http.Request) {
	idS := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idS)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	a, err := h.service.GetAnswer(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrAnswerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		h.log.Error("getAnswer failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *HTTPHandler) deleteAnswer(w http.ResponseWriter, r *http.Request) {
	idS := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idS)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	if err := h.service.DeleteAnswer(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrAnswerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		h.log.Error("deleteAnswer failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}
