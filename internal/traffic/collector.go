package traffic

import (
	"context"
	"strings"

	stats "github.com/xtls/xray-core/app/stats/command"
	"google.golang.org/grpc"
)

type TrafficStat struct {
	Email    string
	Uplink   int64
	Downlink int64
}

type Collector struct {
	grpcAddr string
}

func NewCollector(addr string) *Collector {
	return &Collector{addr}
}

func (c *Collector) Collect(ctx context.Context) ([]TrafficStat, error) {
	conn, err := grpc.Dial(c.grpcAddr, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := stats.NewStatsServiceClient(conn)
	resp, err := client.QueryStats(ctx, &stats.QueryStatsRequest{
		Pattern: "user>>>*>>>traffic>>>*",
		Reset:   true,
	})
	if err != nil {
		return nil, err
	}

	m := map[string]*TrafficStat{}
	for _, s := range resp.Stat {
		parts := strings.Split(s.Name, ">>>")
		if len(parts) != 4 {
			continue
		}
		email := parts[1]
		dir := parts[3]

		ts := m[email]
		if ts == nil {
			ts = &TrafficStat{Email: email}
			m[email] = ts
		}
		if dir == "uplink" {
			ts.Uplink += s.Value
		} else {
			ts.Downlink += s.Value
		}
	}

	var out []TrafficStat
	for _, v := range m {
		out = append(out, *v)
	}
	return out, nil
}
