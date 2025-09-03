package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

type User struct {
	Name string `json:"name"`
	Age  string `json:"age"`
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello Root Route")
}

func teachersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		fmt.Println(r.URL.Path)
		path := strings.TrimPrefix(r.URL.Path, "/teachers/")
		userId := strings.TrimSuffix(path, "/")
		fmt.Println("ID:", userId)
		fmt.Fprintf(w, "Hello Get Method on Teachers Route")

		fmt.Println("Query", r.URL.Query())
		queryParams := r.URL.Query()
		sorty_by := queryParams.Get("key")

	case http.MethodPost:
		fmt.Fprintf(w, "Hello Post Method on Teachers Route")
		return
	case http.MethodPut:
		fmt.Fprintf(w, "Hello Put Method on Teachers Route")
		return
	case http.MethodPatch:
		fmt.Fprintf(w, "Hello Patch Method on Teachers Route")
		return
	case http.MethodDelete:
		fmt.Fprintf(w, "Hello Delete Method on Teachers Route")
		return
	}

	fmt.Fprintf(w, "Hello Teachers Route")
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello Students Route")
}

func execsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello Execs Route")
}

func main() {
	PORT := ":3000"

	http.HandleFunc("/", rootHandler)

	http.HandleFunc("/teachers/", teachersHandler)

	http.HandleFunc("/students/", studentsHandler)

	http.HandleFunc("/execs/", execsHandler)

	fmt.Println("Server is running on port:", PORT)

	err := http.ListenAndServe(PORT, nil)

	if err != nil {
		log.Fatalln("Error starting the server", err)
	}

}
