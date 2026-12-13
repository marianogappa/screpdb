package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/marianogappa/screpdb/internal/propack"
)

var (
	infoboxNameRe = regexp.MustCompile(`(?m)^\|\s*name\s*=\s*([^\n|]*)`)
	hangulNameRe  = regexp.MustCompile(`^[\x{AC00}-\x{D7A3}]{2,5}$`)
)

// koreanInfoboxName returns the Hangul name in a Korean player's infobox. The
// field often trails hanja or a former name ("김택용(金澤容)", "안준호 (formerly
// 안기효)"), so only the leading word counts, and only when it is all Hangul.
func koreanInfoboxName(wikitext, alpha2 string) string {
	if alpha2 != "KR" {
		return ""
	}
	m := infoboxNameRe.FindStringSubmatch(wikitext)
	if m == nil {
		return ""
	}
	name := strings.FieldsFunc(m[1], func(r rune) bool { return r == ' ' || r == '(' })
	if len(name) == 0 || !hangulNameRe.MatchString(name[0]) {
		return ""
	}
	return name[0]
}

// mergeKoreanNames updates data/korean_names.json with the names found this
// run. Entries it did not see (recognised pros outside the pack, or a run
// without -photos) are kept.
func mergeKoreanNames(outDir string, found map[string]string) error {
	path := filepath.Join(outDir, "korean_names.json")
	file := propack.KoreanNamesFile{Names: map[string]string{}}
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &file); err != nil {
			return err
		}
	}
	if file.Names == nil {
		file.Names = map[string]string{}
	}
	for id, name := range found {
		file.Names[id] = name
	}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
