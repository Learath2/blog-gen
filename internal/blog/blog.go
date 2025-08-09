package blog

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"text/template"
	"time"

	"github.com/charmbracelet/log"
)

type Blog struct {
	root *os.Root

	postTemplate *template.Template
	extraStyles map[string]bytes.Buffer

	posts []Post

	PostsByDate []*Post
	PostsByTag map[string][]*Post
}

func TemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"timeYMD": func(t time.Time) string {
			return t.Format(time.DateOnly)
		},
		"timeHuman": func(t time.Time) string {
			return t.Format("January 2, 2006")
		},
	}
}

func readTemplate(templateRoot *os.Root, name string) (*template.Template, error) {
	filename := fmt.Sprintf("%s.tmpl", name)
	data, err := readFile(templateRoot, filename)
	if err != nil {
		return nil, err
	}

	return template.New(name).Funcs(TemplateFuncs()).Parse(string(data))
}

func NewBlog(blogRoot *os.Root) (*Blog, error) {
	blog := Blog{root: blogRoot}

	templateRoot, err := blogRoot.OpenRoot("_templates")
	if err != nil {
		return nil, err
	}
	defer templateRoot.Close()

	blog.postTemplate, err = readTemplate(templateRoot, "blog-post")
	if err != nil {
		return nil, err
	}

	postsRoot, err := blogRoot.OpenRoot("_posts")
	if err != nil {
		return nil, err
	}
	defer postsRoot.Close()

	posts, err := fs.Glob(postsRoot.FS(), "*.md")
	if err != nil {
		return nil, err
	}
	
	blog.extraStyles = make(map[string]bytes.Buffer)
	for _, v := range posts {
		data, err := readFile(postsRoot, v)
		if err != nil {
			return nil, err
		}

		baseName := removeExt(v)
		post, err := NewPost(baseName, data)
		if err != nil {
			return nil, err
		}

		blog.posts = append(blog.posts, *post)
	}

	blog.PostsByDate = make([]*Post, len(blog.posts))
	for i, _ := range blog.posts {
		blog.PostsByDate[i] = &blog.posts[i]
	}

	slices.SortFunc(blog.PostsByDate, func(a, b *Post) int {
		return a.Date.Compare(b.Date)
	})

	blog.PostsByTag = multiGroupBy(blog.posts, func(p *Post) []string {
		return p.Tags
	})

	return &blog, nil
}

func (b *Blog) Write() error {
	for _, p := range b.PostsByDate {
		filename := fmt.Sprintf("%s.html", p.BaseName)
		file, err := b.root.Create(filename)
		if err != nil {
			return err
		}

		defer file.Close()

		err = p.Render(file, b)
		if err != nil {
			return err
		}
	}

	for k, v := range b.extraStyles {
		f, err := b.root.Create(fmt.Sprintf("assets/%s.css", k))
		if err != nil {
			return err
		}

		log.Debug("Writing asset", "file", k)

		defer f.Close()

		_, err = io.Copy(f, &v)
		if err != nil {
			return err
		}
	}

	return nil
}
