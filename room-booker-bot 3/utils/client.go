package utils

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

func Client(r *http.Request, final bool, client *http.Client, webkit string) (*http.Response, error) {
	r.Header.Set("authority", "carletonu.libcal.com")
	r.Header.Set("accept", "application/json, text/javascript, */*; q=0.01")
	r.Header.Set("accept-language", "en-GB,en-US;q=0.9,en;q=0.8")
	if final {
		r.Header.Set("content-type", fmt.Sprintf("multipart/form-data; boundary=----%s", webkit))
	} else {
		r.Header.Set("content-type", "application/x-www-form-urlencoded; charset=UTF-8")
	}
	r.Header.Set("origin", "https://carletonu.libcal.com")
	r.Header.Set("referer", "https://carletonu.libcal.com/spaces?lid=2986&gid=6598&c=0")
	r.Header.Set("sec-ch-ua", `"Google Chrome";v="117", "Not;A=Brand";v="8", "Chromium";v="117"`)
	r.Header.Set("sec-ch-ua-mobile", "?0")
	r.Header.Set("sec-ch-ua-platform", `"macOS"`)
	r.Header.Set("sec-fetch-dest", "empty")
	r.Header.Set("sec-fetch-mode", "cors")
	r.Header.Set("sec-fetch-site", "same-origin")
	r.Header.Set("cache-control", "no-cache")
	r.Header.Set("pragma", "no-cache")
	r.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36")
	r.Header.Set("x-requested-with", "XMLHttpRequest")
	r.URL.Query().Add("random", strconv.FormatInt(time.Now().UnixNano(), 10))
	resp, err := client.Do(r)
	if err != nil {
		return &http.Response{}, errors.New("Error executing request.")
	}

	return resp, nil
}
