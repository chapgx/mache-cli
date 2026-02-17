package cmd

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"g0.codeh.io/chapgx/mache-cli/mache"
	"github.com/racg0092/rhombifer"
	"github.com/racg0092/rhombifer/pkg/models"
)

// TODO: make sure that when downloading the current existsing files are over written
var DownloadCmd = &rhombifer.Command{
	Name:      "download",
	ShortDesc: "Download assets from remote server",
	Run: func(args ...string) error {
		destflag, e := rhombifer.FindFlag("dest")
		if destflag == nil {
			return e
		}

		dest, e := destflag.GetSingleValue()
		if e != nil {
			return e
		}

		destination, e := filepath.Abs(dest)
		if e != nil {
			return e
		}

		cfg, e := mache.GetConfig()
		if e != nil {
			return e
		}

		listurl := fmt.Sprintf("%s/src/list", cfg.Server)
		resp, e := http.Get(listurl)
		if e != nil {
			return e
		}
		defer resp.Body.Close()

		body, e := io.ReadAll(resp.Body)
		if e != nil {
			return e
		}

		assetsflag, e := rhombifer.FindFlag("assets")
		if e != nil && e != rhombifer.ErroFlagNotFound {
			return e
		}

		baseflag, e := rhombifer.FindFlag("base")
		if e != nil && e != rhombifer.ErroFlagNotFound {
			return e
		}

		var base string
		if baseflag != nil {
			base, e = baseflag.GetSingleValue()
			if e != nil {
				return e
			}
		}

		var assets []string
		if assetsflag != nil {
			assets = assetsflag.Values
		}

		list := strings.SplitSeq(string(body), "\n")
		for item := range list {
			if item == "" {
				continue
			}

			if len(assets) != 0 {
				i := item
				item = ""
				if slices.Contains(assets, i) {
					item = i
				}
			}

			if item == "" {
				continue
			}

			resp, e := http.Get(fmt.Sprintf("%s/src/", cfg.Server) + item)
			if e != nil {
				return e
			}

			p := filepath.Join(destination, item)
			f, e := os.OpenFile(p, os.O_CREATE|os.O_WRONLY, os.ModePerm)
			if e != nil {
				return e
			}

			content, e := io.ReadAll(resp.Body)
			if e != nil {
				return e
			}

			if base != "" {
				content = bytes.ReplaceAll(content, []byte(`href="mache.css"`), []byte(`href="`+base+"/"+`mache.css"`))
			}

			_, e = f.WriteAt(content, 0)
			if e != nil {
				return e
			}

			resp.Body.Close()
			f.Close()
		}

		return nil
	},
}

var download_dest = &models.Flag{
	Name:  "dest",
	Short: "destination for the remote assets",
}

var download_assets = &models.Flag{
	Name:  "assets",
	Short: "assets to download",
}

var download_base = &models.Flag{
	Name:  "base",
	Short: "sets the base of the resources for your webserver",
}

func init() {
	r := rhombifer.Root()

	DownloadCmd.AddFlags(download_dest, download_assets, download_base)

	r.AddSub(DownloadCmd)
}
