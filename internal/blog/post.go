package blog

import (
	"bytes"
	"fmt"
	"io"
	"time"

	"github.com/goccy/go-yaml"
)

type PostMeta struct {
	Title string
	Date time.Time
	Tags []string
}

type Post struct {
	*PostMeta

	BaseName string
	Content []byte
}

const YAML_DOC_SEP = "---"
func splitMeta(doc []byte) (*PostMeta, []byte, error) {
	sections := bytes.Split(doc, []byte(YAML_DOC_SEP))	
	if len(sections) < 3 || len(sections[0]) != 0 {
		return nil, nil, fmt.Errorf("malformed file: missing or malformed header")
	}

	var meta PostMeta
	if err := yaml.Unmarshal(sections[1], &meta); err != nil {
		return nil, nil, err
	}

	return &meta, sections[2], nil
}

// This function does not maintain the meta arrays
// In the future the memory requirements will get steeper
// No need to have loaded the rest part at this point
func NewPost(baseName string, raw []byte) (*Post, error) {
	meta, rest, err := splitMeta(raw)
	if err != nil {
		return nil, err
	}

	post := Post{PostMeta: meta, BaseName: baseName, Content: rest}
	return &post, nil
}

func (p *Post) Render(w io.Writer, blog *Blog) error {
	gm, r := newMarkdownUnmarshaller("dracula", blog.extraStyles)
	
	var buf bytes.Buffer
	if err := gm.Convert(p.Content, &buf); err != nil {
		return err
	}

	type PostData struct {
		Title string
		Date time.Time
		Tags []string
		Content string
		ExtraStyles []string
	}
	post := PostData{Title: p.Title, Date: p.Date, Tags: p.Tags, Content: buf.String(), ExtraStyles: r.GetUsedStyles()}

	return blog.postTemplate.Execute(w, post)
}
