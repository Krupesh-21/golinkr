package shortener

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"
)

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortCode   string `json:"short_code"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
	ExpiresAt   string `json:"expires_at,omitempty"`
}

type AllLinksResponse struct {
	ShortenRequest
	ID string `json:"id"`
	ClickCount int `json:"click_count"`
	LastVisited string `json:"last_visited"`
}

func respondError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (s *Service) HandleShorten(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	parsed, err := url.ParseRequestURI(req.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		http.Error(w, "Invalid or unsupported URL", http.StatusBadRequest)
		return
	}

	code, err := s.Shorten(r.Context(), req.URL, 30)
	if err != nil {
		http.Error(w, "Failed to shorten URL", http.StatusInternalServerError)
		return
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	host := r.Host
	shortUrl := scheme + "://" + host + "/" + code
	resp := ShortenResponse{
		ShortCode:   code,
		ShortURL:    shortUrl,
		OriginalURL: req.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (s *Service) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" {
		http.Error(w, "Missing short code", http.StatusBadRequest)
		return
	}

	originalURL, err := s.GetLink(r.Context(), code)
	if err != nil {
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		return
	}

	if originalURL == "" {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusMovedPermanently)
}

func (s *Service) HandleGetStats(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" {
		respondError(w, http.StatusBadRequest, "short code is required")
		return
	}

	stats, err := s.GetStats(r.Context(), code)
	if err != nil {
		log.Printf("stats error for %q: %v", code, err)
		respondError(w, http.StatusInternalServerError, "could not fetch stats")
		return
	}

	if stats == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(stats)
}

func (s *Service) HandleGetAllLinks(w http.ResponseWriter, r *http.Request){
	links,err := s.GetAllLinks(r.Context())

	if err !=nil{
		log.Printf("Fetch all links error: %v",err)
		respondError(w, http.StatusInternalServerError, "could not fetch all links")
		return
	}

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(links)
	if err != nil{
		log.Printf("JSON encode error: %v",err)
	}
}