package cmd

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"g0.codeh.io/chapgx/mache-cli/mache"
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
			return fmt.Errorf("cookie is not set")
		}

		//INFO: access could be on keyring or config file depending on configuration. This could panic i keyring fails
		token := mache.GetAccessToken()

		//INFO: read source directory to upload
		entries, e := os.ReadDir(source)
		if e != nil {
			return e
		}

		var wg sync.WaitGroup
		for _, entry := range entries {

			if entry.IsDir() {
				continue
			}

			req, e := http.NewRequest("POST", fmt.Sprintf("https://%s/src", cfg.Server), nil)
			if e != nil {
				return e
			}

			req.Header.Add("Auth", token)

			webcookie := &http.Cookie{
				Name:     cookie.Name,
				Value:    cookie.Value,
				Path:     cookie.Path,
				HttpOnly: true,
				Secure:   true,
			}
			req.AddCookie(webcookie)

			wg.Add(1)
			go upload(req, filepath.Join(source, entry.Name()), &wg)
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

func upload(r *http.Request, filep string, wg *sync.WaitGroup) {
	//TODO(Richard) A: upload recover on login failure. I need some sort fo share context to

	defer wg.Done()

	file, e := os.Open(filep)
	if e != nil {
		fmt.Println(e)
		return
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, e := writer.CreateFormFile("file", filep)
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
		//TODO(Richard) A.1: read the status and react accordingly
		// ACCESS_EXP
		// NOTAUTH HEADER RECV
		// NOTAUTH
		fmt.Println("error uploading file", resp.Status, filep)
		fmt.Println(string(rbody))
		return
	}

	fmt.Println("uploaded", filep)
	fmt.Println(string(rbody))
}

func init() {
	root := rhombifer.Root()

	UploadCmd.AddFlags(upload_source)

	root.AddSub(UploadCmd)
}
