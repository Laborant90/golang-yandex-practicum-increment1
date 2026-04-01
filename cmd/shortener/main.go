package main

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/lithammer/shortuuid/v4"
)

var urls = map[string]string{}
var mux = http.NewServeMux()

func shortUrlHandler(res http.ResponseWriter, req *http.Request) {

}

func mainPage(res http.ResponseWriter, req *http.Request) {

	if req.Method == http.MethodPost {
		res.WriteHeader(201)

		bodyTxt, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(res, "Unable to read body", http.StatusBadRequest)
			return
		}
		defer req.Body.Close()

		shortUrl := shortuuid.New()

		body := ""

		if shortUrlFromMap, ok := urls[string(bodyTxt)]; ok {

			body = fmt.Sprintf(`http://localhost:8080/` + shortUrlFromMap)

		} else {
			urls["/"+shortUrl] = string(bodyTxt)
			body = fmt.Sprintf(`http://localhost:8080/` + shortUrl)

		}
		res.Write([]byte(body))

		fmt.Println(urls)

	}

	if req.Method == http.MethodGet {
		log.Println(req.URL.Path)
		if shortUrlFromMap, ok := urls[req.URL.Path]; ok {
			log.Println("shortUrl found " + req.URL.Path + ":" + shortUrlFromMap)
			res.Header().Set("Location", shortUrlFromMap)
			res.WriteHeader(307)

		} else {
			log.Println("shortUrl not found " + req.URL.Path)
			res.WriteHeader(500)
			res.Write([]byte(fmt.Sprintf(`error url not found`)))
		}

	}

}

func apiPage(res http.ResponseWriter, req *http.Request) {
	res.Write([]byte("Это страница /api."))
}

func main() {
	mux.HandleFunc(`/`, mainPage)

	err := http.ListenAndServe(`:8080`, mux)

	if err != nil {
		panic(err)
	}
}
