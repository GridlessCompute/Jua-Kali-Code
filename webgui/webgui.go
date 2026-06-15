package webgui

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

//go:embed static/dist
var staticFiles embed.FS


type (
	Status struct {
		Network  bool
		Internal bool
		Hardware bool
	}

	Pool struct {
		URL      string
		Worker   string
		Password string
	}

	PoolMetrics struct {
		Uptime           float64
		LastWorkTime     float64
		WorkReceived     float64
		AcceptedShares   float64
		RejectedShares   float64
		SubmittedShares  float64
		LastAcceptedTime float64
	}

	Memory struct {
		Client        *http.Client
		Pool          Pool
		PoolMetrics   PoolMetrics
		Status        Status
		BatteryConfig BatteryConfig
	}

	PoolsJSON struct {
		Passwd string `json:"passwd"`
		URL    string `json:"url"`
		Wallet string `json:"wallet"`
		Worker string `json:"worker"`
	}

	PrometheusResponse struct {
		Status string `json:"status"`
		Data   struct {
			ResultType string `json:"resultType"`
			Result     []struct {
				Metric map[string]string `json:"metric"`
				Values [][]any           `json:"values"`
			} `json:"result"`
		} `json:"data"`
	}

	TransformedMetric struct {
		Time  string  `json:"time"`
		Value float64 `json:"value"`
	}

	BatteryConfig struct {
		Type           string  `json:"type"`
		MinimumVoltage float64 `json:"minimum_voltage"`
		MaximumVoltage float64 `json:"maximum_voltage"`
	}
)

func Run() {
	fmt.Println("Starting")
	router := gin.Default()

	subFS, err := fs.Sub(staticFiles, "static/dist")
	if err != nil {
		panic(err)
	}

	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/" {
			path = "index.html"
		} else {
			path = path[1:]
		}

		if _, err := subFS.Open(path); err == nil {
			c.FileFromFS(path, http.FS(subFS))
			return
		}

		c.FileFromFS("index.html", http.FS(subFS))
	})

	var mem Memory = Memory{
		BatteryConfig: BatteryConfig{Type: "Lead Acid", MinimumVoltage: 12.0, MaximumVoltage: 14.0},
	}

	unixSocketClient := &http.Client{
		Transport: &http.Transport{
			DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
				return net.Dial("unix", "/tmp/bluecollar.sock")
			},
		},
	}

	mem.Client = unixSocketClient

	router.GET("/status", mem.getStatus)
	router.GET("/metrics/power/current_hour_watts", mem.getMetricsPowerCurrentHourWatts)
	router.GET("/metrics/pool", mem.getMetricsPool)
	router.GET("/metrics/power/day", mem.getMetricsPowerDay)
	router.GET("/metrics/power/month", mem.getMetricsPowerMonth)
	router.GET("/miner/pool", mem.getMinerPool)
	router.GET("/battery", mem.getBattery)

	router.POST("/miner/pool", mem.postMinerPool)
	router.POST("/status", mem.postStatus)
	router.POST("/battery", mem.postBattery)

	fmt.Printf("Starting server at port 8080\n")
	if err := router.Run(); err != nil {
		fmt.Println(err)
	}
}

func (m *Memory) postMinerPool(ctx *gin.Context) {
	var pool Pool
	var poolInfo PoolsJSON

	ctx.BindJSON(&pool)
	fmt.Printf("POOL REQ: %v\n", pool)

	poolInfo.Passwd = pool.Password
	poolInfo.URL = pool.URL
	poolInfo.Wallet = pool.Worker
	poolInfo.Worker = pool.Worker

	body, err := json.Marshal(poolInfo)
	if err != nil {
		fmt.Printf("error while Marshaling JSON POST miner/pool: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
	}

	res, err := m.Client.Post("http://unix/miner/pool", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Printf("error while POST miner/pool: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
	}

	ctx.JSON(res.StatusCode, res.Body)
}

func (m *Memory) postStatus(ctx *gin.Context) {
	var (
		hardwareAction string = "service OK"
		internalAction string = "service OK"
		networkAction  string = "service OK"
	)

	if m.Status.Hardware == false {
		cmd := exec.Command("sudo", "systemctl", "restart", "bluecollarSerial")
		output, err := cmd.CombinedOutput()
		if err != nil {
			hardwareAction = "Failed to restart"
		}
		fmt.Println(string(output))
	}

	if m.Status.Internal == false {
		// reboot internal here
		cmd := exec.Command("sudo", "systemctl", "restart", "bluecollarCore")
		output, err := cmd.CombinedOutput()
		if err != nil {
			internalAction = "Failed to restart"
		}
		fmt.Println(string(output))
	}

	if m.Status.Network == false {
		// reboot network here
		cmd := exec.Command("sudo", "systemctl", "restart", "NetworkManager")
		output, err := cmd.CombinedOutput()
		if err != nil {
			networkAction = "Failed to restart"
		}
		fmt.Println(string(output))
	}

	ctx.JSON(200, gin.H{
		"hardware": hardwareAction,
		"internal": internalAction,
		"network":  networkAction,
	})
}

func (m *Memory) getMetricsPowerCurrentHourWatts(ctx *gin.Context) {
	now := time.Now()
	last12Hours := now.Add(-12 * time.Hour) // Query for the last 12 hours
	queryWatts := fmt.Sprintf(
		"http://localhost:9090/api/v1/query_range?query=%s&start=%s&end=%s&step=15m", // 15-minute step
		url.QueryEscape("bluecollar_watts"),
		url.QueryEscape(last12Hours.Format(time.RFC3339)),
		url.QueryEscape(now.Format(time.RFC3339)),
	)

	resWatts, err := http.Get(queryWatts)
	if err != nil {
		fmt.Printf("error while getting prometheus Watt metrics for current hour: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	bodyWatts, err := io.ReadAll(resWatts.Body)
	if err != nil {
		fmt.Printf("error reading body GET metrics/power/current_hour_watts: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var promResponseWatts PrometheusResponse
	if err := json.Unmarshal(bodyWatts, &promResponseWatts); err != nil {
		fmt.Printf("error parsing prometheus Watts response for current hour: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var transformedMetrics []TransformedMetric
	if len(promResponseWatts.Data.Result) > 0 {
		values := promResponseWatts.Data.Result[0].Values
		for _, value := range values {
			valStr, ok := value[1].(string)
			if !ok {
				continue
			}

			watts, err := strconv.ParseFloat(valStr, 64)
			if err != nil {
				continue
			}

			// Format the timestamp for the past 12 hours (e.g., "HH:MM")
			timestamp := int64(value[0].(float64)) // Prometheus returns timestamp as float64
			t := time.Unix(timestamp, 0)
			timeLabel := t.Format("15:04") // e.g., "14:30"

			transformedMetrics = append(transformedMetrics, TransformedMetric{
				Time:  timeLabel,
				Value: watts,
			})
		}
	}

	ctx.JSON(200, transformedMetrics)
}

func (m *Memory) getMetricsPool(ctx *gin.Context) {
	var poolMetricsJSON PoolMetrics

	res, err := m.Client.Get("http://unix/metrics/pool")
	if err != nil {
		fmt.Printf("error GET metrics/pool: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("error reading body GET metrics/pool: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
	}

	if err := json.Unmarshal(body, &poolMetricsJSON); err != nil {
		fmt.Printf("error parsing body json GET metrics/pool: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
	}

	m.PoolMetrics = poolMetricsJSON

	ctx.JSON(200, m.PoolMetrics)
}

func (m *Memory) getMetricsPowerDay(ctx *gin.Context) {
	now := time.Now()
	last24Hours := now.Add(-24 * time.Hour)

	queryKWH := fmt.Sprintf(
		"http://localhost:9090/api/v1/query_range?query=%s&start=%s&end=%s&step=1h",
		url.QueryEscape("avg_over_time(bluecollar_watts[1h]) / 1000"),
		url.QueryEscape(last24Hours.Format(time.RFC3339)),
		url.QueryEscape(now.Format(time.RFC3339)),
	)

	fmt.Printf("QUERY: %s\n", queryKWH)

	resKWH, err := http.Get(queryKWH)
	if err != nil {
		fmt.Printf("error while getting prometheus KWH metrics: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	bodyKWH, err := io.ReadAll(resKWH.Body)
	if err != nil {
		fmt.Printf("error reading body GET metrics/power/day KWH: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("QUERY BODY: %s\n", string(bodyKWH))

	var promResponseKWH PrometheusResponse
	if err := json.Unmarshal(bodyKWH, &promResponseKWH); err != nil {
		fmt.Printf("error parsing prometheus KWH response: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var transformedMetrics []TransformedMetric
	// Process KWH data for past hours
	if len(promResponseKWH.Data.Result) > 0 {
		values := promResponseKWH.Data.Result[0].Values
		for i, value := range values {
			// Skip the last value, as it's the current, incomplete hour
			if i == len(values)-1 {
				continue
			}
			valStr, ok := value[1].(string)
			if !ok {
				continue
			}

			kwh, err := strconv.ParseFloat(valStr, 64)
			if err != nil {
				continue
			}

			// Calculate the hour difference from the current time
			timestamp := int64(value[0].(float64)) // Prometheus returns timestamp as float64
			t := time.Unix(timestamp, 0)
			diff := now.Sub(t)
			hoursAgo := int(diff.Hours())

			timeLabel := fmt.Sprintf("-%dh", hoursAgo)

			transformedMetrics = append(transformedMetrics, TransformedMetric{
				Time:  timeLabel,
				Value: kwh,
			})
		}
	}

	ctx.JSON(200, transformedMetrics)
}

func (m *Memory) getMetricsPowerMonth(ctx *gin.Context) {
	now := time.Now()
	last7Days := now.Add(-7 * 24 * time.Hour)

	query := fmt.Sprintf("http://localhost:9090/api/v1/query_range?query=%s&start=%s&end=%s&step=24h",
		url.QueryEscape("bluecollar_aux_current_sensor"),
		url.QueryEscape(last7Days.Format(time.RFC3339)),
		url.QueryEscape(now.Format(time.RFC3339)),
	)

	res, err := http.Get(query)
	if err != nil {
		fmt.Printf("error while getting prometheus metrics for month: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("error reading body GET metrics/power/month: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var promResponse PrometheusResponse
	if err := json.Unmarshal(body, &promResponse); err != nil {
		fmt.Printf("error parsing prometheus response for month: %v", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	var transformedMetrics []TransformedMetric
	if len(promResponse.Data.Result) > 0 {
		values := promResponse.Data.Result[0].Values
		for i, value := range values {
			valStr, ok := value[1].(string)
			if !ok {
				continue
			}

			kwh, err := strconv.ParseFloat(valStr, 64)
			if err != nil {
				continue
			}

			var timeLabel string
			if i == len(values)-1 {
				timeLabel = "Today"
			} else {
				timeLabel = fmt.Sprintf("-%dd", len(values)-1-i)
			}

			transformedMetrics = append(transformedMetrics, TransformedMetric{
				Time:  timeLabel,
				Value: kwh,
			})
		}
	}

	ctx.JSON(200, transformedMetrics)
}

func (m *Memory) getBattery(ctx *gin.Context) {
	var battinfo BatteryConfig

	res, err := m.Client.Get("http://unix/battery")
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if err := json.Unmarshal(body, &battinfo); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, battinfo)
}

func (m *Memory) postBattery(ctx *gin.Context) {
	var batteryConfig BatteryConfig
	if err := ctx.BindJSON(&batteryConfig); err != nil {
		fmt.Printf("error while binding JSON for POST /battery: %v", err)
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// Validate the battery type
	if batteryConfig.Type != "Lead Acid" && batteryConfig.Type != "LiFePo" {
		ctx.JSON(400, gin.H{"error": "Invalid battery type. Must be 'Lead Acid' or 'LiFePo'"})
		return
	}

	// Validate minimum voltage
	if batteryConfig.MinimumVoltage <= 0 {
		ctx.JSON(400, gin.H{"error": "Minimum voltage must be a positive number"})
		return
	}

	// Validate maximum voltage
	if batteryConfig.MaximumVoltage <= 0 {
		ctx.JSON(400, gin.H{"error": "Maximum voltage must be a positive number"})
		return
	}

	if batteryConfig.MaximumVoltage <= batteryConfig.MinimumVoltage {
		ctx.JSON(400, gin.H{"error": "Maximum voltage must be greater than minimum voltage"})
		return
	}

	body, err := json.Marshal(batteryConfig)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "Failed to marshal battery config"})
		return
	}

	_, err = m.Client.Post("http://unix/battery", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Printf("failed to post battery config to core: %v", err)
		ctx.JSON(500, nil)
		return
	}

	m.BatteryConfig = batteryConfig
	fmt.Printf("Battery config set to: Type=%s, MinimumVoltage=%f V, MaximumVoltage=%f V\n", m.BatteryConfig.Type, m.BatteryConfig.MinimumVoltage, m.BatteryConfig.MaximumVoltage)
	ctx.JSON(200, gin.H{"message": "Battery config updated successfully"})
}

func (m *Memory) getMinerPool(ctx *gin.Context) {
	var poolInfo PoolsJSON

	res, err := m.Client.Get("http://unix/miner/pool")
	if err != nil {
		fmt.Printf("error GET miner/pool: %v\n", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
	}

	if res == nil {
		ctx.JSON(500, gin.H{"error": "empty response"})
		return
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("error parsing body GET miner/pool: %v\n", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("body: %s\n", string(body))

	if err := json.Unmarshal(body, &poolInfo); err != nil {
		fmt.Printf("error parsing json GET miner/pool: %v\n", err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	m.Pool.Password = poolInfo.Passwd
	m.Pool.URL = poolInfo.URL
	m.Pool.Worker = poolInfo.Worker

	ctx.JSON(200, m.Pool)
}

func (m *Memory) getStatus(ctx *gin.Context) {
	var status Status

	coreStatus, err := CheckService("bluecollarCore")
	if err != nil {
		fmt.Printf("failed to get service status for Core: %v\n", err)
	}

	hardwareStatus, err := CheckService("bluecollarSerial")
	if err != nil {
		fmt.Printf("failed to get service status for Serial: %v\n", err)
	}

	internalStatus, err := CheckService("NetworkManager")
	if err != nil {
		fmt.Printf("failed to get service status for NetworkManager: %v\n", err)
	}

	status.Internal = coreStatus
	status.Hardware = hardwareStatus
	status.Network = internalStatus

	ctx.JSON(200, gin.H{
		"network":  status.Network,
		"internal": status.Internal,
		"hardware": status.Hardware,
	})
}

func CheckService(service string) (bool, error) {
	cmd := exec.Command("systemctl", "status", service)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, err
	}

	serviceStatusLines := strings.Lines(string(output))
	for line := range serviceStatusLines {
		lineWords := strings.Fields(line) // Use Fields to split by whitespace
		for _, word := range lineWords {
			if word == "active" || word == "running" {
				return true, nil
			}
		}
	}

	return false, nil
}
