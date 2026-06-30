package apiserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/andrej200/GoProject/internal/app/model"
	"github.com/andrej200/GoProject/internal/app/store"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	"github.com/sirupsen/logrus"
)

const (
	sessionName        = "restapi"
	ctxKeyUser  ctxKey = iota
	ctxKeyRequestID
)

var (
	errIncorrectEmailOrPassword = errors.New("incorrect email or password")
	errNotAuthenticated         = errors.New("not authenticated")
)

type ctxKey int8

type server struct {
	router       *mux.Router
	logger       *logrus.Logger
	store        store.Store
	sessionStore sessions.Store
	// fmap         map[string]*os.File
}

// newServer ...
func newServer(store store.Store, sessionStore sessions.Store) *server {
	s := &server{
		router:       mux.NewRouter(),
		logger:       logrus.New(),
		store:        store,
		sessionStore: sessionStore,
		// fmap:         make(map[string]*os.File),
	}

	s.configureRouter()

	return s
}

// ServeHTTP ...
func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// if origin := r.Header.Get("Origin"); origin != "" {
	// 	w.Header().Set("Access-Control-Allow-Origin", origin)
	// 	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	// 	w.Header().Set("Access-Control-Allow-Headers", "X-Requested-With, Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
	// }
	// // Stop here for a Preflighted OPTIONS request.
	// if r.Method == "OPTIONS" {
	// 	return
	// }
	// // Lets Gorilla work
	s.router.ServeHTTP(w, r)
}

// configureRouter ...
func (s *server) configureRouter() {
	s.router.Use(s.setRequestID)
	s.router.Use(s.logRequest)
	// s.router.Use(handlers.CORS(handlers.AllowedOrigins([]string{"*"}),
	// 	handlers.AllowedHeaders([]string{"Content-Type", "X-Requested-With"}),
	// 	handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "OPTIONS"})))
	s.router.HandleFunc("/users", s.handleUsersCreate()).Methods("POST")
	s.router.HandleFunc("/sessions", s.handleSessionsCreate()).Methods("POST")

	photosDwnl := s.router.PathPrefix("/api/v1").Subrouter()
	photosDwnl.HandleFunc("/photo", s.uploadFile()).Methods("POST", "OPTIONS")
	// photosDwnl.HandleFunc("/photo", s.withCORS()).Methods("OPTIONS")

	private := s.router.PathPrefix("/private").Subrouter()
	private.Use(s.authenticateUser)
	private.HandleFunc("/whoami", s.handleWhoami()).Methods("GET")
}

// setRequestID ...
func (s *server) setRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// if r.Method == http.MethodOptions {
		// 	w.Header().Set("Access-Control-Allow-Origin", "*")
		// 	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		// 	w.Header().Set("Access-Control-Allow-Headers", "X-Requested-With, Origin, Content-Type")
		// 	return
		// }

		id := uuid.New().String()
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyRequestID, id)))
	})
}

// Simple wrapper to Allow CORS.
// func (s *server) withCORS(next http.HandlerFunc) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		// Check the origin is valid.
// 		origin := r.Header.Get("Origin")
// 		// If it is, allow CORS.
// 		if origin != "" {
// 			w.Header().Set("Access-Control-Allow-Origin", origin)
// 			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
// 			w.Header().Set("Access-Control-Allow-Headers", "X-Requested-With, Accept, Content-Type, Content-Length, Accept-Encoding, Content-Range, Authorization")
// 			w.Header().Set("Access-Control-Max-Age", "86400")
// 		}
// 	}
// }

// logRequest ...
func (s *server) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger := s.logger.WithFields(logrus.Fields{
			"remote_addr": r.RemoteAddr,
			"request_id":  r.Context().Value(ctxKeyRequestID),
		})
		logger.Infof("started %s %s", r.Method, r.RequestURI)

		start := time.Now()
		rw := &responseWriter{w, http.StatusOK}

		next.ServeHTTP(rw, r)

		logger.Infof("completed with %d %s in %v",
			rw.code,
			http.StatusText(rw.code),
			time.Now().Sub(start))
	})
}

// authenticateUser ...
func (s *server) authenticateUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sessions, err := s.sessionStore.Get(r, sessionName)
		if err != nil {
			s.error(w, r, http.StatusInternalServerError, err)
			return
		}

		id, ok := sessions.Values["user_id"]
		if !ok {
			s.error(w, r, http.StatusUnauthorized, errNotAuthenticated)
			return
		}

		u, err := s.store.User().Find(id.(string))
		if err != nil {
			s.error(w, r, http.StatusUnauthorized, errNotAuthenticated)
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyUser, u)))

	})
}

// uploadFile ...
func (s *server) uploadFile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//http.MethodOptions
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "X-Requested-With, Accept, Content-Type, Content-Length, Accept-Encoding, Content-Range, Authorization")
		if r.Method == "OPTIONS" {
			return
		}

		// var fv *os.File
		file, header, e := r.FormFile("file")
		fmt.Println("Имя файла: ", header.Filename)

		// f, ok := s.fmap[header.Filename]
		// if !ok {
		f, e := os.OpenFile(header.Filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if e != nil {
			fmt.Println("Ошибка открытия/содания файла: ", e.Error())
			s.error(w, r, http.StatusBadRequest, e)
			return
		}
		fmt.Println("Дескриптор: ", f)
		// s.fmap[header.Filename] = f
		// }

		// fmt.Println("Дескриптор: ", f)

		// if f == nil {
		// 	f, e = os.OpenFile(header.Filename, os.O_APPEND|os.O_CREATE|os.O_RDWR, os.ModeAppend)
		// 	if e != nil {
		// 		s.error(w, r, http.StatusBadRequest, e)
		// 	}
		// }

		if _, e := io.Copy(f, file); e != nil {
			s.error(w, r, http.StatusBadRequest, e)
			f.Close()
			// delete(s.fmap, header.Filename)
			return
		}

		isFileUploadCompleted := func(r *http.Request) bool {
			contentRangeHeader := r.Header.Get("Content-Range")
			rangeAndSize := strings.Split(contentRangeHeader, "/")
			rangeParts := strings.Split(rangeAndSize[0], "-")

			rangeMax, e := strconv.Atoi(rangeParts[1])
			if e != nil {
				s.error(w, r, http.StatusBadRequest, e)
				return true
			}

			fileSize, e := strconv.Atoi(rangeAndSize[1])
			if e != nil {
				s.error(w, r, http.StatusBadRequest, e)
				return true
			}

			return fileSize == rangeMax
		}

		if isFileUploadCompleted(r) {
			// uploadToGoogle(c, f)
			if e = f.Close(); e != nil {
				s.error(w, r, http.StatusBadRequest, e)
				// delete(s.fmap, header.Filename)
				return
			}

			s.respond(w, r, http.StatusOK, fmt.Sprintf("file load %s\n", header.Filename))
		}

		// s.respond(w, r, http.StatusOK, nil)
	}
}

// handleWhoami ...
func (s *server) handleWhoami() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.respond(w, r, http.StatusOK, r.Context().Value(ctxKeyUser).(*model.User))
	}
}

// handleUsersCreate ...
func (s *server) handleUsersCreate() http.HandlerFunc {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		req := &request{}
		// fmt.Printf("Body: %+v", r.Body)
		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			fmt.Println("1Email: ", req.Email)
			fmt.Println("1Password: ", req.Password)
			s.error(w, r, http.StatusBadRequest, err)
			return
		}
		fmt.Println("2Email: ", req.Email)
		fmt.Println("2Password: ", req.Password)
		u := &model.User{
			Email:     req.Email,
			Password2: req.Password,
		}
		fmt.Printf("1model Users %+v\n", u)
		if err := s.store.User().Create(u); err != nil {
			s.error(w, r, http.StatusUnprocessableEntity, err)
			return
		}
		fmt.Printf("2model Users %+v\n", u)
		u.Sanitize()
		s.respond(w, r, http.StatusCreated, u)
	}
}

// handleSessionsCreate ...
func (s *server) handleSessionsCreate() http.HandlerFunc {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		req := &request{}
		// fmt.Printf("SBody: %+v", r.Body)
		if err := json.NewDecoder(r.Body).Decode(req); err != nil {
			fmt.Println("S1Email: ", req.Email)
			fmt.Println("S1Password: ", req.Password)
			s.error(w, r, http.StatusBadRequest, err)
			return
		}
		fmt.Println("S2Email: ", req.Email)
		fmt.Println("S2Password: ", req.Password)

		u, err := s.store.User().FindByEmail(req.Email)

		if err != nil || !u.ComparePassword(req.Password) {
			s.error(w, r, http.StatusUnauthorized, errIncorrectEmailOrPassword)
			return
		}
		fmt.Println("1UID: ", u.ID)
		session, err := s.sessionStore.Get(r, sessionName)
		if err != nil {
			s.error(w, r, http.StatusInternalServerError, err)
			return
		}
		fmt.Println("2UID: ", u.ID)
		session.Values["user_id"] = u.ID
		if err := s.sessionStore.Save(r, w, session); err != nil {
			s.error(w, r, http.StatusInternalServerError, err)
			return
		}

		s.respond(w, r, http.StatusOK, nil)
	}
}

func (s *server) error(w http.ResponseWriter, r *http.Request, code int, err error) {
	s.respond(w, r, code, map[string]string{"server error": err.Error()})
}

func (s *server) respond(w http.ResponseWriter, r *http.Request, code int, data interface{}) {
	w.WriteHeader(code)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}
