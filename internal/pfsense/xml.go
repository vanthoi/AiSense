// Package pfsense reads a configuration backup of pfSense (config.xml) and
// puts what AiSense has too into an AiSense configuration.
package pfsense

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strings"
)

// node is one element. The file names elements after interfaces and the like,
// so it is read as a tree and not into fixed types.
type node struct {
	XMLName xml.Name
	Text    string `xml:",chardata"`
	Kids    []node `xml:",any"`
}

// all returns the elements at a path such as "filter/rule".
func (n *node) all(path string) []*node {
	if n == nil {
		return nil
	}
	name, rest, deeper := strings.Cut(path, "/")
	var out []*node
	for i := range n.Kids {
		if k := &n.Kids[i]; k.XMLName.Local == name {
			if deeper {
				out = append(out, k.all(rest)...)
			} else {
				out = append(out, k)
			}
		}
	}
	return out
}

func (n *node) one(path string) *node {
	if a := n.all(path); len(a) > 0 {
		return a[0]
	}
	return nil
}

func (n *node) has(path string) bool { return n.one(path) != nil }

func (n *node) get(path string) string {
	if k := n.one(path); k != nil {
		return strings.TrimSpace(k.Text)
	}
	return ""
}

func read(b []byte) (*node, error) {
	if bytes.Contains(b[:min(len(b), 200)], []byte("---- BEGIN config.xml ----")) {
		return nil, errors.New("this pfSense backup is encrypted; download it again without a password")
	}
	var root node
	if err := xml.Unmarshal(b, &root); err != nil || root.XMLName.Local != "pfsense" {
		return nil, errors.New("this is not a pfSense configuration backup (config.xml)")
	}
	return &root, nil
}
