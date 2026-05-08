package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

type previewResponse struct {
	Path        string `json:"path"`
	FileType    string `json:"file_type"`
	ContentHead string `json:"content_head"`
}

func main() {
	if err := os.MkdirAll("fixtures", 0o755); err != nil {
		log.Fatal(err)
	}
	defaultFile := filepath.Join("fixtures", "default_path.txt")
	if _, err := os.Stat(defaultFile); err != nil {
		_ = os.WriteFile(defaultFile, []byte("sample fixture content\n"), 0o644)
	}

	http.HandleFunc("/preview", previewHandler)
	log.Println("Vulnerable server running on http://localhost:8092")
	log.Println("Try: /preview?path=fixtures/default_path.txt")
	log.Fatal(http.ListenAndServe(":8092", nil))
}

func previewHandler(w http.ResponseWriter, r *http.Request) {
	userPath := r.URL.Query().Get("path")
	if userPath == "" {
		userPath = "fixtures/default_path.txt"
	}

	fileOut, err := exec.Command("file", "-b", userPath).CombinedOutput()
	if err != nil {
		http.Error(w, fmt.Sprintf("file command failed: %v (%s)", err, string(fileOut)), http.StatusBadRequest)
		return
	}

	raw, err := os.ReadFile(userPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("read failed: %v", err), http.StatusBadRequest)
		return
	}

	head := string(raw)
	if len(head) > 200 {
		head = head[:200]
	}

	resp := previewResponse{
		Path:        userPath,
		FileType:    string(fileOut),
		ContentHead: head,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
