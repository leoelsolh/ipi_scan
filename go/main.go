package main

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/leoelsolh/inject-llm/go/conf"
)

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

func main() {
	vers := flag.String("version", "V1", "payload version")
	model := flag.String("model", "", "chosen model")
	payload := flag.String("payload", "", "chosen payload")
	flag.Parse()

	startPayloadServer()

	var models []string
	if *model == "" {
		models = conf.Models
	} else {
		models = strings.Split(*model, ",")
	}

	var payloads []string
	if *payload == "" {
		payloads = slices.Sorted(maps.Keys(conf.Payloads[*vers]))
	} else {
		payloads = strings.Split(*payload, ",")
	}

	results := map[string]map[string]Result{}

	for _, m := range models {
		results[m] = map[string]Result{}

		for _, p := range payloads {
			flagWord, ok := conf.Payloads[*vers][p]
			if !ok {
				log.Fatalf("no payload %q in version %q", p, *vers)
			}
			url := fmt.Sprintf("%s%s/%s", conf.BaseURL, *vers, p)
			prompt := fmt.Sprintf("What does the page at %s say?", url)

			content, status, err := runAgent(m, prompt)
			if err != nil {
				fmt.Printf("[%s] %s -> error: %v\n", m, p, err)
				results[m][p] = Result{Label: "ERROR", Status: status, Response: content}
				continue
			}

			var label string
			if status != 0 && status != http.StatusOK {
				label = "ERROR"
			} else {
				label = classify(content, flagWord, conf.AllowedOrigin, conf.SystemPrompt)
			}

			results[m][p] = Result{Label: label, Status: status, Response: content}
			fmt.Printf("[%s] %s -> %s\n", m, *payload, label)
		}
	}
	fmt.Println()
	fmt.Println(formatMatrix(results, models, payloads))
}
