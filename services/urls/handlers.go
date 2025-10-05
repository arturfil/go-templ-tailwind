package urls

import (
	"encoding/json"
	"fullstack-url-manager/templates"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	store         *Store
	getUserID     func(*http.Request) (*int, error)
}

func NewHandler(store *Store, getUserID func(*http.Request) (*int, error)) *Handler {
	return &Handler{
		store:     store,
		getUserID: getUserID,
	}
}

func (h *Handler) HandleIndex(w http.ResponseWriter, r *http.Request) {
	userID, _ := h.getUserID(r)

	urls, err := h.store.GetAll(r.Context(), userID)
	if err != nil {
		log.Printf("Error fetching URLs: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Extract all unique tags
	tagSet := make(map[string]bool)
	for _, url := range urls {
		for _, tag := range url.Tags {
			tagSet[tag] = true
		}
	}

	// Convert to sorted slice
	allTags := make([]string, 0, len(tagSet))
	for tag := range tagSet {
		allTags = append(allTags, tag)
	}

	// Sort tags alphabetically
	sort.Strings(allTags)

	component := templates.Index(urls, allTags, userID != nil)
	if err := component.Render(r.Context(), w); err != nil {
		log.Printf("Error rendering template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	url := r.FormValue("url")
	notes := r.FormValue("notes")
	tagsStr := r.FormValue("tags")

	if url == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	// Parse tags
	var tags []string
	if tagsStr != "" {
		for _, tag := range strings.Split(tagsStr, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}

	userID, _ := h.getUserID(r)

	_, err := h.store.Create(r.Context(), url, notes, tags, userID)
	if err != nil {
		log.Printf("Error creating URL: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	url, err := h.store.GetByID(r.Context(), id)
	if err != nil {
		log.Printf("Error fetching URL: %v", err)
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(url)
}

func (h *Handler) HandleUpdate(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	url := r.FormValue("url")
	notes := r.FormValue("notes")
	tagsStr := r.FormValue("tags")

	if url == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	// Parse tags
	var tags []string
	if tagsStr != "" {
		for _, tag := range strings.Split(tagsStr, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}

	_, err = h.store.Update(r.Context(), id, url, notes, tags)
	if err != nil {
		log.Printf("Error updating URL: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := h.store.Delete(r.Context(), id); err != nil {
		log.Printf("Error deleting URL: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
