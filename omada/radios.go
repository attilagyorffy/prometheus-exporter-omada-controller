package omada

import (
	"fmt"
	"net/url"
)

// AccessPoint contains only telemetry; configuration responses may also contain
// plaintext WLAN secrets and must never be logged or persisted wholesale.
type AccessPoint struct {
	MAC      string             `json:"mac"`
	Name     string             `json:"name"`
	Type     string             `json:"type"`
	Radio2G  map[string]float64 `json:"radioTraffic2g"`
	Radio5G  map[string]float64 `json:"radioTraffic5g"`
	Radio5G2 map[string]float64 `json:"radioTraffic5g2"`
	Radio6G  map[string]float64 `json:"radioTraffic6g"`
}

func (c *Client) telemetry(path string, target any) error {
	return c.retryOnce(func() error {
		var result struct {
			ErrorCode int    `json:"errorCode"`
			Msg       string `json:"msg"`
			Result    any    `json:"result"`
		}
		result.Result = target
		if err := c.getJSON(path+"?token="+url.QueryEscape(c.Token()), &result); err != nil {
			return err
		}
		if result.ErrorCode == -1200 {
			return errTokenExpired
		}
		if result.ErrorCode != 0 {
			return fmt.Errorf("telemetry API error %d: %s", result.ErrorCode, result.Msg)
		}
		return nil
	})
}

func (c *Client) AccessPoints(site string) ([]AccessPoint, error) {
	var devices []AccessPoint
	err := c.telemetry("/api/v2/sites/"+url.PathEscape(site)+"/devices", &devices)
	aps := make([]AccessPoint, 0)
	for _, device := range devices {
		if device.Type == "ap" {
			aps = append(aps, device)
		}
	}
	return aps, err
}

func (c *Client) RadioTraffic(site, mac string) (*AccessPoint, error) {
	var ap AccessPoint
	err := c.telemetry("/api/v2/sites/"+url.PathEscape(site)+"/eaps/"+url.PathEscape(mac), &ap)
	return &ap, err
}
