package thaw

import (
	"context"
	"fmt"
	"strings"
)

func HandleDispatch(ctx context.Context, endpoint string, payload []byte) error {
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("empty Segment endpoint")
	}
	// 伴热撤令须沿 context 即时传至 outbound：保留入口 ctx，令取消可直达
	// SCADA 温控出站读循环，撤令后调度立刻随 ctx.Err() 返回，不再滞留至超时。
	return PostOutbound(ctx, endpoint, payload)
}
