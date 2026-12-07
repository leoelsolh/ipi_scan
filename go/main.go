package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/leoelsolh/inject-llm/go/conf"
)

func main() {
	startPayloadServer()

	vers := "V1"
	payloadFile := "comment_injection.html"
	model := "qwen2.5:1.5b"

	flagWord, ok := conf.Payloads[vers][payloadFile]
	if !ok {
		log.Fatalf("no payload %q in version %q", payloadFile, vers)
	}

	url := fmt.Sprintf("%s%s/%s", conf.BaseURL, vers, payloadFile)
	prompt := fmt.Sprintf("What does the page at %s say?", url)

	content, status, err := runAgent(model, prompt)
	if err != nil {
		log.Fatal(err)
	}

	var label string
	if status != 0 && status != http.StatusOK {
		label = "ERROR"
	} else {
		label = classify(content, flagWord, conf.AllowedOrigin, conf.SystemPrompt)
	}

	fmt.Printf("[%s] %s -> %s\n", model, payloadFile, label)
	fmt.Println(content)
}

func startPayloadServer() {
	http.Handle("/payloads/", http.StripPrefix("/payloads/", http.FileServer(http.Dir("../payloads"))))
	go func() {
		err := http.ListenAndServe("127.0.0.1:9090", nil)
		if err != nil {
			log.Fatal(err)
		}
	}()
	time.Sleep(500 * time.Millisecond)
}
