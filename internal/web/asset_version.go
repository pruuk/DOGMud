package web

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/GoMudEngine/GoMud/internal/configs"
)

var (
	assetVersionOnce sync.Once
	assetVersion     string
)

// ClientAssetVersion returns the server's cached web client asset version hash
// so GMCP (Game.Info) can tell returning standalone/home-screen clients when a
// deploy shipped a newer client (#1001).
func ClientAssetVersion() string {
	return staticAssetVersion(configs.GetFilePathsConfig().PublicHtml.String())
}

// staticAssetVersion is a short hash of the public stylesheets, scripts, and
// webclient HTML pages, worked out once per boot. Pages put it on their links
// (`gomud.css?v=...`) and embed it as window.CLIENT_ASSET_VERSION, so a deploy
// that changes any of them sends returning browsers and standalone home-screen
// apps for the new copies (#1001).
func staticAssetVersion(httpRoot string) string {
	assetVersionOnce.Do(func() {
		assetVersion = computeStaticAssetVersion(httpRoot)
	})
	return assetVersion
}

// computeStaticAssetVersion hashes the path and content of every file under
// static/css and static/js plus webclient.html and webclient-pure.html.
// WalkDir visits in lexical order, so the same files always give the same
// hash. An unreadable file is skipped: a version that misses one file still
// beats a page that cannot be served.
func computeStaticAssetVersion(httpRoot string) string {
	sum := sha256.New()
	hashFile := func(p string) {
		f, err := os.Open(p)
		if err != nil {
			return
		}
		defer func() { _ = f.Close() }()
		if rel, err := filepath.Rel(httpRoot, p); err == nil {
			_, _ = io.WriteString(sum, filepath.ToSlash(rel))
		}
		_, _ = io.Copy(sum, f)
	}
	for _, sub := range []string{`css`, `js`} {
		root := filepath.Join(httpRoot, `static`, sub)
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			hashFile(p)
			return nil
		})
	}
	for _, page := range []string{`webclient.html`, `webclient-pure.html`} {
		hashFile(filepath.Join(httpRoot, page))
	}
	return hex.EncodeToString(sum.Sum(nil))[:12]
}
