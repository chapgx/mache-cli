package cmd

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"g0.codeh.io/chapgx/mache-cli/mache"
	. "github.com/chapgx/assert/v2"
	"github.com/racg0092/rhombifer"
	"github.com/racg0092/rhombifer/pkg/models"
)

var UploadCmd = &rhombifer.Command{
	Name:      "upload",
	ShortDesc: "Uploads mache local recourses to the server",
	Run: func(args ...string) error {

		uflag, e := rhombifer.FindFlag("source")
		if uflag == nil {
			return e
		}

		source := uflag.Values[0]

		source, e = filepath.Abs(source)
		if e != nil {
			return e
		}

		cfg, e := mache.GetConfig()
		if e != nil {
			return e
		}

		cookie := cfg.Credential.Cookie
		if cookie.IsNil() {
			return fmt.Errorf("Error: Missing information. If you have not logged in, try to login to the server")
		}

		//INFO: read source directory to upload
		entries, e := os.ReadDir(source)
		if e != nil {
			return e
		}

		worker := make(chan string, len(entries)+2)
		var wg sync.WaitGroup
		go upload(worker, &wg)
		for _, entry := range entries {
			//BUG: upload has bug on windows that the file name end ups
			// being the entire path
			if entry.IsDir() {
				continue
			}

			fpath := filepath.Join(source, entry.Name())
			worker <- fpath
			wg.Add(1)
		}

		wg.Wait()
		return nil
	},
}

var upload_source = &models.Flag{
	Name:     "source",
	Short:    "Source to upload",
	Required: true,
}

// upload listens to the worker channel for files to upload
func upload(worker chan string, wg *sync.WaitGroup) {
	for filep := range worker {

		cfg, e := mache.GetConfig()
		Assert(e == nil, e) //INFO: something is completly wrong if cfg is nil at this point

		r, e := http.NewRequest("POST", fmt.Sprintf("%s/src", cfg.Server), nil)
		Assert(e == nil, e) //INFO: if wa can't create a request object something is terrible wrong

		token := mache.GetAccessToken()
		cookie := cfg.Credential.Cookie

		r.Header.Add("Auth", token)

		webcookie := &http.Cookie{
			Name:     cookie.Name,
			Value:    cookie.Value,
			Path:     cookie.Path,
			HttpOnly: true,
			Secure:   true,
		}
		r.AddCookie(webcookie)

		file, e := os.Open(filep)
		if e != nil {
			fmt.Println(e)
			return
		}
		defer file.Close()

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		part, e := writer.CreateFormFile("file", filepath.Base(filep))
		if e != nil {
			fmt.Println(e)
			return
		}

		if _, e = io.Copy(part, file); e != nil {
			fmt.Println(e)
			return
		}
		writer.Close()

		r.Header.Set("Content-Type", writer.FormDataContentType())
		r.Body = io.NopCloser(body)

		resp, e := http.DefaultClient.Do(r)
		if e != nil {
			fmt.Println(e)
			return
		}
		defer resp.Body.Close()

		rbody, e := io.ReadAll(resp.Body)
		if e != nil {
			fmt.Println(e)
			return
		}

		if resp.StatusCode != http.StatusOK {
			reply := fmt.Sprint(string(rbody))
			reply = strings.ReplaceAll(reply, "\n", "")
			switch reply {
			case mache.UPLOAD_ACCESS_EXP:
				if cfg.Credential.Managed == mache.ManagerKeyring {
					if mache.Relogin() {
						fmt.Println("re authenticated")
						fmt.Println("re-sending file", filep)
						worker <- filep
						continue
					}
				}
				fmt.Println("acces expired")
				os.Exit(1)
			default:
				fmt.Println("error uploading file", resp.Status, filep)
				fmt.Printf("%q\n", reply)
				os.Exit(1)
			}
		}

		fmt.Println("uploaded", filep)
		fmt.Println(string(rbody))
		wg.Done()
	}

}

func init() {
	root := rhombifer.Root()

	UploadCmd.AddFlags(upload_source)

	root.AddSub(UploadCmd)
}
