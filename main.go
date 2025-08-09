package main

import (
	"learath2/blog-gen/internal/blog"
	"os"

	"github.com/charmbracelet/log"
)

func main() {
	log.SetLevel(log.DebugLevel)

	if len(os.Args) != 2 { 
		log.Fatalf("Usage: %s <blog-path>\n", os.Args[0])
	}

	log.Info("Generating blog", "path", os.Args[1])

	blogRoot, err := os.OpenRoot(os.Args[1])
	if err != nil {
		log.Fatal("Couldn't open blog root", err)
	}

	blog, err := blog.NewBlog(blogRoot)
	if err != nil {
		log.Fatal("Couldn't generate blog", "error", err)
	}

	err = blog.Write()
	if err != nil {
		log.Fatal("Couldn't write blog", "error", err)
	}

	os.Exit(0)
}
