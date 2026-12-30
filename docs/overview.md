# Overview — Jump Consistent Hash & Maglev Router

- **Suitable Users:** Cache clusters, sharded key-value stores & L4 load balancer builders
- **Pain Point:** Modulo sharding (hash % N) causes thundering-herd cache misses whenever a single node restarts or scales.
- **Pipeline:** Hash abstraction → routing tables → membership updates → routing API
- **ROI Benchmark:** Limits key reshuffling to 1/N with O(1) Maglev routing
