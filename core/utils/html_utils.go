package utils

import (
	"bytes"
	"io"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func RewriteRelativeURLs(htmlContent string, baseURL *url.URL) (string, error) {
	if baseURL == nil {
		return htmlContent, nil
	}
	tokenizer := html.NewTokenizer(strings.NewReader(htmlContent))
	var result bytes.Buffer
	for {
		tokenType := tokenizer.Next()
		if tokenType == html.ErrorToken {
			if tokenizer.Err() == io.EOF {
				return result.String(), nil
			}
			return "", tokenizer.Err()
		}

		token := tokenizer.Token()
		if tokenType == html.StartTagToken || tokenType == html.SelfClosingTagToken {
			for i, attr := range token.Attr {
				attrKey := strings.ToLower(attr.Key)
				switch attrKey {
				case "href", "src", "action", "poster", "background", "data-src":
					resolvedURL, err := resolveURL(baseURL, attr.Val)
					if err == nil {
						token.Attr[i].Val = resolvedURL
					}
				case "data-srcset":
					rewrittenSrcset, err := rewriteSrcset(baseURL, attr.Val)
					if err == nil {
						token.Attr[i].Val = rewrittenSrcset
					}
				}
			}
		}
		result.WriteString(token.String())
	}
}

func resolveURL(base *url.URL, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" || strings.HasPrefix(path, "data:") || strings.HasPrefix(path, "http:") || strings.HasPrefix(path, "https:") || strings.HasPrefix(path, "//") {
		return path, nil
	}
	relativeURL, err := url.Parse(path)
	if err != nil {
		return path, err
	}
	return base.ResolveReference(relativeURL).String(), nil
}

func rewriteSrcset(base *url.URL, srcset string) (string, error) {
	if srcset == "" {
		return "", nil
	}

	parts := strings.Split(srcset, ",")
	rewrittenParts := make([]string, len(parts))

	for i, part := range parts {
		trimmedPart := strings.TrimSpace(part)
		urlAndDescriptor := strings.Fields(trimmedPart)
		if len(urlAndDescriptor) == 0 {
			rewrittenParts[i] = ""
			continue
		}

		path := urlAndDescriptor[0]
		descriptor := ""
		if len(urlAndDescriptor) > 1 {
			descriptor = " " + strings.Join(urlAndDescriptor[1:], " ")
		}

		resolvedURL, err := resolveURL(base, path)
		if err != nil {

			rewrittenParts[i] = trimmedPart
		} else {
			rewrittenParts[i] = resolvedURL + descriptor
		}
	}

	return strings.Join(rewrittenParts, ", "), nil
}
