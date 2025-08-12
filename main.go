package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	// Start ffmpeg in the background
	go runFFmpeg()

	// Serve index.html at "/"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})

	// Serve HLS files under /hls/
	http.Handle("/hls/", http.StripPrefix("/hls/", http.FileServer(http.Dir("./hls"))))

	fmt.Println("Serving web player on http://localhost:8585/")
	log.Fatal(http.ListenAndServe(":8585", nil))
}

func runFFmpeg() {
	hlsDir := "hls"
	os.MkdirAll(hlsDir, 0755)
	files, _ := filepath.Glob(filepath.Join(hlsDir, "*"))
	for _, f := range files {
		os.Remove(f)
	}
	cmd := exec.Command("ffmpeg",
		"-listen", "1",
		"-i", "rtmp://0.0.0.0:1935/live/stream",
		"-c:v", "copy",
		"-c:a", "aac",
		"-f", "hls",
		"-hls_time", "2",
		"-hls_list_size", "5",
		"-hls_flags", "delete_segments",
		filepath.Join(hlsDir, "stream.m3u8"),
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	fmt.Println("Waiting for RTMP stream at rtmp://localhost:1935/live/stream...")
	if err := cmd.Run(); err != nil {
		log.Fatalf("ffmpeg exited: %v", err)
	}
}