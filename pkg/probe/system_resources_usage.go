// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package probe

import (
	"fmt"
	"log"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/prometheus-community/fortigate_exporter/pkg/fortigatehttpclient"
)

func probeSystemResourceUsage(c fortigatehttpclient.FortiHTTP, _ *TargetMetadata) ([]prometheus.Metric, bool) {
	var (
		mResCPU = prometheus.NewDesc(
			"fortigate_cpu_usage_ratio",
			"Current resource usage ratio of system CPU, per core",
			[]string{"processor"}, nil,
		)
		mResMemory = prometheus.NewDesc(
			"fortigate_memory_usage_ratio",
			"Current resource usage ratio of system memory",
			[]string{}, nil,
		)
		mResSession = prometheus.NewDesc(
			"fortigate_current_sessions",
			"Current amount of sessions, per IP version",
			[]string{"protocol"}, nil,
		)
	)

	type resUsage struct {
		Current float64
	}
	type resContainer struct {
		CPU []resUsage
		Mem []resUsage
		// Ignore "disk", we get that from log/current-disk-usage instead with better resolution
		Session  []resUsage
		Session6 []resUsage
		// TODO(bluecmd): These are TODO
		// Setuprate []resUsage
		// Setuprate6 []resUsage
		// NpuSession []resUsage `json:"npu_session"`
		// NpuSession6 []resUsage `json:"npu_session6"`
		// NturboSession []resUsage  `json:"nturbo_session"`
		// NturboSession6 []resUsage `json:"nturbo_session6"`
		// DiskLograte []resUsage `json:"disk_lograte"`
		// FazLograte []resUsage `json:"faz_lograte"`
		// ForticloudLograte []resUsage `json:"forticloud_lograte"`
	}
	type systemResourceUsage struct {
		Results resContainer
		VDOM    string
	}
	var sr systemResourceUsage

	if err := c.Get("api/v2/monitor/system/resource/usage", "interval=1-min&scope=global", &sr); err != nil {
		log.Printf("Error: %v", err)
		return nil, false
	}

	m := []prometheus.Metric{}
	// CPU[0] is the average over all cores, ignore it
	cores := sr.Results.CPU
	if len(cores) > 0 {
		cores = cores[1:]
	}
	for i, cpu := range cores {
		m = append(m, prometheus.MustNewConstMetric(
			mResCPU, prometheus.GaugeValue, float64(cpu.Current)/100.0, fmt.Sprintf("%d", i),
		))
	}
	if len(sr.Results.Mem) > 0 {
		m = append(m, prometheus.MustNewConstMetric(mResMemory, prometheus.GaugeValue, float64(sr.Results.Mem[0].Current)/100.0))
	}
	if len(sr.Results.Session) > 0 {
		m = append(m, prometheus.MustNewConstMetric(mResSession, prometheus.GaugeValue, float64(sr.Results.Session[0].Current), "ipv4"))
	}
	if len(sr.Results.Session6) > 0 {
		m = append(m, prometheus.MustNewConstMetric(mResSession, prometheus.GaugeValue, float64(sr.Results.Session6[0].Current), "ipv6"))
	}
	return m, true
}

func probeSystemResourceUsagePerVdom(c fortigatehttpclient.FortiHTTP, _ *TargetMetadata) ([]prometheus.Metric, bool) {
	var (
		mResCPU = prometheus.NewDesc(
			"fortigate_vdom_cpu_usage_ratio",
			"Current resource usage ratio of CPU, per VDOM",
			[]string{"vdom"}, nil,
		)
		mResMemory = prometheus.NewDesc(
			"fortigate_vdom_memory_usage_ratio",
			"Current resource usage ratio of memory, per VDOM",
			[]string{"vdom"}, nil,
		)
		mResSession = prometheus.NewDesc(
			"fortigate_vdom_current_sessions",
			"Current amount of sessions, per VDOM and IP version",
			[]string{"vdom", "protocol"}, nil,
		)
	)

	type resUsage struct {
		Current float64
	}
	type resContainer struct {
		CPU []resUsage
		Mem []resUsage
		// Ignore "disk", we get that from log/current-disk-usage instead with better resolution
		Session  []resUsage
		Session6 []resUsage
		// TODO(bluecmd): These are TODO
		// Setuprate []resUsage
		// Setuprate6 []resUsage
		// DiskLograte []resUsage `json:"disk_lograte"`
		// FazLograte []resUsage `json:"faz_lograte"`
		// ForticloudLograte []resUsage `json:"forticloud_lograte"`
	}
	type systemResourceUsage struct {
		Results resContainer
		VDOM    string
	}
	var sr []systemResourceUsage

	if err := c.Get("api/v2/monitor/system/resource/usage", "interval=1-min&vdom=*", &sr); err != nil {
		log.Printf("Error: %v", err)
		return nil, false
	}
	m := []prometheus.Metric{}
	for _, s := range sr {
		if len(s.Results.CPU) > 0 {
			m = append(m, prometheus.MustNewConstMetric(mResCPU, prometheus.GaugeValue, float64(s.Results.CPU[0].Current)/100.0, s.VDOM))
		}
		if len(s.Results.Mem) > 0 {
			m = append(m, prometheus.MustNewConstMetric(mResMemory, prometheus.GaugeValue, float64(s.Results.Mem[0].Current)/100.0, s.VDOM))
		}
		if len(s.Results.Session) > 0 {
			m = append(m, prometheus.MustNewConstMetric(mResSession, prometheus.GaugeValue, float64(s.Results.Session[0].Current), s.VDOM, "ipv4"))
		}
		if len(s.Results.Session6) > 0 {
			m = append(m, prometheus.MustNewConstMetric(mResSession, prometheus.GaugeValue, float64(s.Results.Session6[0].Current), s.VDOM, "ipv6"))
		}
	}
	return m, true
}
