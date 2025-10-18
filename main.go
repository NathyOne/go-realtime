package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/rs/cors"
)

func main() {
	myRouter := http.HandlerFunc(chat)

	c := cors.New(cors.Options{

		AllowedOrigins: []string{
			"http://your-frontend-domain.com",
			"https://another-approved-domain.org",
			"http://localhost:3000",
			"http://127.0.0.1:5500/frontend/index.html",
		},

		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},

		AllowCredentials: true,

		MaxAge: 300,
	})
	handlerWithCORS := c.Handler(myRouter)
	err := http.ListenAndServe(":9000", handlerWithCORS)
	if err != nil {
		fmt.Printf("error", err)
	}
}
func chat(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	tokens := []string{"this", "is", "me", "in", "real", "time", "using", "go"}

	for _, token := range tokens {
		content := fmt.Sprintf("realtime data: %s\n\n", string(token))

		w.Write([]byte(content))
		w.(http.Flusher).Flush()

		time.Sleep(time.Millisecond * 1000)
	}

}
