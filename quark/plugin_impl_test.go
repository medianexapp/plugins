package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/medianexapp/plugin_api/plugin"
)

func TestPluginImpl(t *testing.T) {

	p := NewPluginImpl()
	auth, err := p.GetAuth()

	if err != nil {
		t.Fatal(err)
	}

	if len(auth.AuthMethods) != 2 {
		t.Fatal("auth methods count != 2")
	}

	cookie := plugin.String(``)

	auth.AuthMethods[0].Method.(*plugin.AuthMethod_Formdata).Formdata.FormItems[0] = &plugin.Formdata_FormItem{
		Value: cookie,
	}
	d, err := p.CheckAuthMethod(auth.AuthMethods[0])
	if err != nil {
		t.Fatal("err", err)
	}

	err = p.CheckAuthData(d.AuthDataBytes)
	if err != nil {
		t.Fatal(err)
	}
	// t.Log(p.convertCookie(p.cookies))

	dirEntryResp, err := p.GetDirEntry(&plugin.GetDirEntryRequest{
		Path:     "/",
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range dirEntryResp.FileEntries {
		if entry.FileType != plugin.FileEntry_FileTypeFile {
			continue
		}
		fileResResp, err := p.GetFileResource(&plugin.GetFileResourceRequest{
			FilePath:  "/" + entry.Name,
			FileEntry: entry,
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("file resourece %+v\n", fileResResp.FileResourceData[0])
	}

}

func TestQuarkQrcode(t *testing.T) {
	p := NewPluginImpl()

	auth, err := p.GetAuth()
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(auth.AuthMethods[0].Method)
	for {
		res, err := p.CheckAuthMethod(auth.AuthMethods[1])
		if err != nil {
			t.Fatal(err)
		}
		if res != nil {
			fmt.Println(res)
			err = p.CheckAuthData(res.AuthDataBytes)
			if err != nil {
				t.Fatal(err)
			}
			break
		}
		time.Sleep(time.Second * 5)
	}
}

func TestCheck(t *testing.T) {
	resp, err := http.Get("https://www.baidu.com")
	if err != nil {
		t.Fatal(err)
	}
	cookieHeader := parseCookie(resp.Header)
	fmt.Println(cookieHeader)
	fmt.Println(http.ParseCookie(string(cookieHeader)))
}
