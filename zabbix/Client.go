package zabbix

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/yakumo-saki/zabbix-getter/ylog"
)

type Client struct {
	VersionString string // expected "7.0.0" after init()
	Url           string
	User          string
	Password      string

	//
	Token string
}

const NOT_INIT = "NOT_INITIALIZED"

func NewClient(url string, user string, password string) *Client {
	c := new(Client)
	c.Url = url
	c.User = user
	c.Password = password

	c.Token = NOT_INIT
	c.VersionString = NOT_INIT

	return c
}

// Initialize
func (c *Client) Init() {
	var logger = ylog.GetLogger()

	ver, err := c.GetZabbixVersion()
	if err != nil {
		panic("Could not get zabbix version " + err.Msg)
	}

	logger.D("Got zabbix version: " + ver)
	c.VersionString = ver

}

// Logout from zabbix
func (c *Client) Logout() error {
	var logger = ylog.GetLogger()
	jsonStr, err := marshalAPIRequest("user.logout", []interface{}{}, c.Token, 9999)
	if err != nil {
		return &ZabbixError{Msg: "Error while creating API request. (user.logout)", Err: err}
	}
	logger.T("Sending", redactJSONSecrets([]byte(jsonStr), false))

	req, _ := http.NewRequest("POST", c.Url, bytes.NewBuffer([]byte(jsonStr)))
	req.Header.Set("Content-Type", "application/json")

	client := new(http.Client)
	resp, err := client.Do(req)
	if err != nil {
		return &ZabbixError{Msg: "Error while API request. (user.logout)", Err: err}
	}

	// expected result
	// {"jsonrpc": "2.0", "result": true, "id": 9999 }
	byteArray, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	logger.T("Response", redactJSONSecrets(byteArray, false))

	// parse JSON
	var decode_data logoutResult
	if err := json.Unmarshal(byteArray, &decode_data); err != nil {
		return err
	}

	if !decode_data.Result {
		return fmt.Errorf("zabbix response is false at (user.logout)")
	}
	return nil
}

func (c *Client) IsBefore54() bool {
	if !c.IsInitialized() {
		panic("not intiialized!")
	}
	comparison, err := compareVersions(c.VersionString, "5.4.0")
	if err != nil {
		ylog.GetLogger().W("Could not parse Zabbix version: ", c.VersionString)
		return false
	}
	return comparison < 0
}

func (c *Client) IsAfter70() bool {
	if !c.IsInitialized() {
		panic("not intiialized!")
	}
	comparison, err := compareVersions(c.VersionString, "7.0.0")
	if err != nil {
		ylog.GetLogger().W("Could not parse Zabbix version: ", c.VersionString)
		return false
	}
	return comparison >= 0
}

func compareVersions(left string, right string) (int, error) {
	leftParts, leftSuffix, err := parseVersion(left)
	if err != nil {
		return 0, err
	}
	rightParts, rightSuffix, err := parseVersion(right)
	if err != nil {
		return 0, err
	}

	for i := range leftParts {
		if leftParts[i] < rightParts[i] {
			return -1, nil
		}
		if leftParts[i] > rightParts[i] {
			return 1, nil
		}
	}

	if leftSuffix == rightSuffix {
		return 0, nil
	}
	if leftSuffix == "" {
		return 1, nil
	}
	if rightSuffix == "" {
		return -1, nil
	}
	return strings.Compare(leftSuffix, rightSuffix), nil
}

func parseVersion(version string) ([3]int, string, error) {
	var parts [3]int
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	versionParts := strings.SplitN(version, ".", 4)
	if len(versionParts) < 3 {
		return parts, "", fmt.Errorf("invalid version %q", version)
	}

	for i := 0; i < 2; i++ {
		value, err := strconv.Atoi(versionParts[i])
		if err != nil || value < 0 {
			return parts, "", fmt.Errorf("invalid version %q", version)
		}
		parts[i] = value
	}

	patch := versionParts[2]
	digitCount := 0
	for digitCount < len(patch) && patch[digitCount] >= '0' && patch[digitCount] <= '9' {
		digitCount++
	}
	if digitCount == 0 {
		return parts, "", fmt.Errorf("invalid version %q", version)
	}
	value, err := strconv.Atoi(patch[:digitCount])
	if err != nil {
		return parts, "", fmt.Errorf("invalid version %q", version)
	}
	parts[2] = value

	suffix := patch[digitCount:]
	if len(versionParts) == 4 {
		suffix += "." + versionParts[3]
	}
	if buildIndex := strings.IndexByte(suffix, '+'); buildIndex >= 0 {
		suffix = suffix[:buildIndex]
	}
	suffix = strings.TrimPrefix(suffix, "-")
	return parts, suffix, nil
}

func (c *Client) IsInitialized() bool {
	var logger = ylog.GetLogger()

	if c.VersionString == NOT_INIT {
		logger.T("Not initialized: " + c.VersionString)
		return false
	}

	return true
}
