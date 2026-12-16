package net

import (
	"fmt"
	"io"
	"net/http"

	"gitlab.com/uniget-org/cli/internal/common"
	"gitlab.com/uniget-org/cli/internal/constants"
	"gitlab.com/uniget-org/cli/pkg/logging"
)

func FetchURL(url string) ([]byte, error) {
	logging.Debugf("Fetching %s", url)

	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return []byte{}, fmt.Errorf("failed to create request: %s", err)
	}
	req.Header.Set("User-Agent", fmt.Sprintf("%s/%s", constants.ProjectName, common.GetBuildVersion()))
	resp, err := client.Do(req) // #nosec G704 -- Called from internal functions with controlled URLs
	if err != nil {
		return []byte{}, fmt.Errorf("failed fetch url: %s", err)
	}
	defer func() {
		err := resp.Body.Close()
		if err != nil {
			logging.Warning.Printfln("failed to close response body: %s", err)
		}
	}()

	if resp.StatusCode >= 400 {
		return []byte{}, fmt.Errorf("failed to fetch url: %s", resp.Status)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return []byte{}, fmt.Errorf("failed to read url: %s", err)
	}

	return bodyBytes, nil
}
