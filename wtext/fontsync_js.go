//go:build js && wasm

package wtext

// The browser half of font sync (fontsync.go): which stored files still
// have to go up, and where files that came down are kept. Every function
// here runs on a goroutine, never on a JS-invoked callback — they wait on
// the store's promises and on the app's transport.

import "syscall/js"

// fontSyncRecordName is the store's record of the files already uploaded.
const fontSyncRecordName = "synced.json"

func readFontSyncRecord(dir js.Value, tag string) map[string]bool {
	data, ok := readStoreText(dir, fontSyncRecordName, maxFontSyncRecordLen)
	if !ok {
		return map[string]bool{}
	}
	return decodeFontSyncRecord(data, tag)
}

func writeFontSyncRecord(dir js.Value, tag string, set map[string]bool) {
	if err := writeDocFontFile(dir, fontSyncRecordName, encodeFontSyncRecord(tag, set)); err != nil {
		G.Logf(1, "wtext: the record of synced document fonts was not written (they will be sent again): %v\n", err)
	}
}

// syncStoredFiles uploads, when sync is on, the files just stored that
// the record does not list yet. Called by the store goroutine, holding the
// store gate; the uploads themselves run on a goroutine of their own,
// without the gate, which they take again only to update the record.
func syncStoredFiles(dir js.Value, files []WebFontSource) {
	fs := openFontSync()
	if fs == nil {
		return
	}
	sent := readFontSyncRecord(dir, fs.tag)
	var pending []WebFontSource
	for _, s := range files {
		if s.sum != "" && !sent[s.sum] {
			pending = append(pending, s)
		}
	}
	if len(pending) == 0 {
		fs.close()
		return
	}
	go func() {
		defer fs.close()
		var done []string
		for _, s := range pending {
			if err := fs.upload(s.sum, s.Data); err != nil {
				G.Logf(1, "wtext: a document font file was not sent to the app's server: %v\n", err)
				continue
			}
			done = append(done, s.sum)
		}
		if len(done) == 0 {
			return
		}
		docFontStoreGate <- struct{}{}
		defer func() { <-docFontStoreGate }()
		dir, err := openDocFontDir(true)
		if err != nil {
			return
		}
		set := readFontSyncRecord(dir, fs.tag)
		for _, sum := range done {
			set[sum] = true
		}
		writeFontSyncRecord(dir, fs.tag, set)
	}()
}

// fetchMissingFaces brings back from the app's server, when sync is on,
// the faces the private store lacks, adds them to have, and keeps them in
// the store (listed as already uploaded). It returns how many came back.
func fetchMissingFaces(refs []docFontRef, have map[string][]byte) int {
	fs := openFontSync()
	if fs == nil {
		return 0
	}
	defer fs.close()
	got := fs.fetchMissing(refs, have)
	if len(got) == 0 {
		return 0
	}
	for sum, data := range got {
		have[sum] = data
	}
	if DocFontStoreLimit() == 0 {
		return len(got) // the app keeps no document fonts between sessions
	}
	docFontStoreGate <- struct{}{}
	defer func() { <-docFontStoreGate }()
	dir, err := openDocFontDir(true)
	if err != nil {
		G.Logf(1, "wtext: fonts from the app's server are kept for this session only: %v\n", err)
		return len(got)
	}
	var kept []string
	for sum, data := range got {
		if err := writeDocFontFile(dir, sum, data); err != nil {
			G.Logf(1, "wtext: a document font file from the app's server was not stored: %v\n", err)
			continue
		}
		kept = append(kept, sum)
	}
	if len(kept) > 0 {
		set := readFontSyncRecord(dir, fs.tag)
		for _, sum := range kept {
			set[sum] = true
		}
		writeFontSyncRecord(dir, fs.tag, set)
		touchDocFontIndex(dir, kept)
	}
	return len(got)
}
