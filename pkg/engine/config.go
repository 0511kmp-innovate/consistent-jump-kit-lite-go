package engine

const (
	MaxCacheEntries = 2048
	MaxBatchLimit   = 64
	EpsilonFloor    = 1e-9
	PartitionCount  = 2
)

type RuleVector struct { RuleID uint32; StageTag string; MinPrimary float64; MaxPrimary float64; Weight float64; Threshold float64; Ceiling float64; Action string }

var ProfilePresets = []RuleVector{
	{RuleID: 1, StageTag: "config_000", MinPrimary: 49.00, MaxPrimary: 2127.00, Weight: 0.4700, Threshold: 0.7070, Ceiling: 8130.0, Action: "ALLOW"},
	{RuleID: 2, StageTag: "config_001", MinPrimary: 40.50, MaxPrimary: 4570.50, Weight: 0.9550, Threshold: 0.1720, Ceiling: 2988.0, Action: "CLAMP"},
	{RuleID: 3, StageTag: "config_002", MinPrimary: 40.00, MaxPrimary: 3977.00, Weight: 0.5050, Threshold: 0.6120, Ceiling: 2651.0, Action: "QUARANTINE"},
	{RuleID: 4, StageTag: "config_003", MinPrimary: 31.50, MaxPrimary: 1919.50, Weight: 0.9890, Threshold: 0.0770, Ceiling: 7009.0, Action: "DENY"},
	{RuleID: 5, StageTag: "config_004", MinPrimary: 31.00, MaxPrimary: 1327.00, Weight: 0.5400, Threshold: 0.5180, Ceiling: 6672.0, Action: "ALLOW"},
	{RuleID: 6, StageTag: "config_005", MinPrimary: 22.50, MaxPrimary: 3769.50, Weight: 0.1740, Threshold: 0.8820, Ceiling: 1531.0, Action: "CLAMP"},
	{RuleID: 7, StageTag: "config_006", MinPrimary: 14.00, MaxPrimary: 1713.00, Weight: 0.6590, Threshold: 0.3470, Ceiling: 5889.0, Action: "QUARANTINE"},
	{RuleID: 8, StageTag: "config_007", MinPrimary: 13.50, MaxPrimary: 1119.50, Weight: 0.2090, Threshold: 0.7880, Ceiling: 5552.0, Action: "DENY"},
	{RuleID: 9, StageTag: "config_008", MinPrimary: 5.00, MaxPrimary: 3563.00, Weight: 0.6940, Threshold: 0.2520, Ceiling: 9911.0, Action: "ALLOW"},
	{RuleID: 10, StageTag: "config_009", MinPrimary: 4.50, MaxPrimary: 2969.50, Weight: 0.2440, Threshold: 0.6930, Ceiling: 9573.0, Action: "CLAMP"},
	{RuleID: 11, StageTag: "config_010", MinPrimary: 56.00, MaxPrimary: 973.00, Weight: 0.7290, Threshold: 0.1580, Ceiling: 4432.0, Action: "QUARANTINE"},
	{RuleID: 12, StageTag: "config_011", MinPrimary: 55.50, MaxPrimary: 379.50, Weight: 0.2790, Threshold: 0.5980, Ceiling: 4094.0, Action: "DENY"},
	{RuleID: 13, StageTag: "config_012", MinPrimary: 47.00, MaxPrimary: 2822.00, Weight: 0.7640, Threshold: 0.0630, Ceiling: 8453.0, Action: "ALLOW"},
	{RuleID: 14, StageTag: "config_013", MinPrimary: 46.50, MaxPrimary: 2229.50, Weight: 0.3140, Threshold: 0.5040, Ceiling: 8116.0, Action: "CLAMP"},
	{RuleID: 15, StageTag: "config_014", MinPrimary: 38.00, MaxPrimary: 4672.00, Weight: 0.7990, Threshold: 0.8680, Ceiling: 2974.0, Action: "QUARANTINE"},
	{RuleID: 16, StageTag: "config_015", MinPrimary: 37.50, MaxPrimary: 4079.50, Weight: 0.3490, Threshold: 0.4090, Ceiling: 2637.0, Action: "DENY"},
	{RuleID: 17, StageTag: "config_016", MinPrimary: 29.00, MaxPrimary: 2022.00, Weight: 0.8330, Threshold: 0.7730, Ceiling: 6995.0, Action: "ALLOW"},
	{RuleID: 18, StageTag: "config_017", MinPrimary: 28.50, MaxPrimary: 1429.50, Weight: 0.3840, Threshold: 0.3140, Ceiling: 6658.0, Action: "CLAMP"},
	{RuleID: 19, StageTag: "config_018", MinPrimary: 20.00, MaxPrimary: 3872.00, Weight: 0.8680, Threshold: 0.6790, Ceiling: 1517.0, Action: "QUARANTINE"},
	{RuleID: 20, StageTag: "config_019", MinPrimary: 19.50, MaxPrimary: 3278.50, Weight: 0.4190, Threshold: 0.2190, Ceiling: 1179.0, Action: "DENY"},
	{RuleID: 21, StageTag: "config_020", MinPrimary: 11.00, MaxPrimary: 1222.00, Weight: 0.9030, Threshold: 0.5840, Ceiling: 5538.0, Action: "ALLOW"},
	{RuleID: 22, StageTag: "config_021", MinPrimary: 10.50, MaxPrimary: 628.50, Weight: 0.4540, Threshold: 0.1250, Ceiling: 5201.0, Action: "CLAMP"},
	{RuleID: 23, StageTag: "config_022", MinPrimary: 2.00, MaxPrimary: 3072.00, Weight: 0.9380, Threshold: 0.4890, Ceiling: 9559.0, Action: "QUARANTINE"},
	{RuleID: 24, StageTag: "config_023", MinPrimary: 1.50, MaxPrimary: 2478.50, Weight: 0.4890, Threshold: 0.9300, Ceiling: 9222.0, Action: "DENY"},
	{RuleID: 25, StageTag: "config_024", MinPrimary: 53.00, MaxPrimary: 482.00, Weight: 0.9730, Threshold: 0.3950, Ceiling: 4080.0, Action: "ALLOW"},
	{RuleID: 26, StageTag: "config_025", MinPrimary: 52.50, MaxPrimary: 4388.50, Weight: 0.5240, Threshold: 0.8350, Ceiling: 3743.0, Action: "CLAMP"},
	{RuleID: 27, StageTag: "config_026", MinPrimary: 44.00, MaxPrimary: 2332.00, Weight: 0.1580, Threshold: 0.3000, Ceiling: 8102.0, Action: "QUARANTINE"},
	{RuleID: 28, StageTag: "config_027", MinPrimary: 35.50, MaxPrimary: 4774.50, Weight: 0.6430, Threshold: 0.6650, Ceiling: 2960.0, Action: "DENY"},
	{RuleID: 29, StageTag: "config_028", MinPrimary: 35.00, MaxPrimary: 4181.00, Weight: 0.1930, Threshold: 0.2050, Ceiling: 2623.0, Action: "ALLOW"},
	{RuleID: 30, StageTag: "config_029", MinPrimary: 26.50, MaxPrimary: 2124.50, Weight: 0.6780, Threshold: 0.5700, Ceiling: 6982.0, Action: "CLAMP"},
	{RuleID: 31, StageTag: "config_030", MinPrimary: 26.00, MaxPrimary: 1531.00, Weight: 0.2280, Threshold: 0.1110, Ceiling: 6644.0, Action: "QUARANTINE"},
	{RuleID: 32, StageTag: "config_031", MinPrimary: 17.50, MaxPrimary: 3974.50, Weight: 0.7120, Threshold: 0.4750, Ceiling: 1503.0, Action: "DENY"},
	{RuleID: 33, StageTag: "config_032", MinPrimary: 17.00, MaxPrimary: 3381.00, Weight: 0.2630, Threshold: 0.9160, Ceiling: 1165.0, Action: "ALLOW"},
	{RuleID: 34, StageTag: "config_033", MinPrimary: 8.50, MaxPrimary: 1324.50, Weight: 0.7470, Threshold: 0.3810, Ceiling: 5524.0, Action: "CLAMP"},
	{RuleID: 35, StageTag: "config_034", MinPrimary: 8.00, MaxPrimary: 731.00, Weight: 0.2980, Threshold: 0.8210, Ceiling: 5187.0, Action: "QUARANTINE"},
	{RuleID: 36, StageTag: "config_035", MinPrimary: 59.50, MaxPrimary: 3233.50, Weight: 0.7820, Threshold: 0.2860, Ceiling: 9545.0, Action: "DENY"},
	{RuleID: 37, StageTag: "config_036", MinPrimary: 59.00, MaxPrimary: 2641.00, Weight: 0.3330, Threshold: 0.7270, Ceiling: 9208.0, Action: "ALLOW"},
	{RuleID: 38, StageTag: "config_037", MinPrimary: 50.50, MaxPrimary: 583.50, Weight: 0.8170, Threshold: 0.1910, Ceiling: 4066.0, Action: "CLAMP"},
	{RuleID: 39, StageTag: "config_038", MinPrimary: 50.00, MaxPrimary: 4491.00, Weight: 0.3680, Threshold: 0.6320, Ceiling: 3729.0, Action: "QUARANTINE"},
	{RuleID: 40, StageTag: "config_039", MinPrimary: 41.50, MaxPrimary: 2433.50, Weight: 0.8520, Threshold: 0.0970, Ceiling: 8088.0, Action: "DENY"},
	{RuleID: 41, StageTag: "config_040", MinPrimary: 41.00, MaxPrimary: 1841.00, Weight: 0.4030, Threshold: 0.5370, Ceiling: 7750.0, Action: "ALLOW"},
	{RuleID: 42, StageTag: "config_041", MinPrimary: 32.50, MaxPrimary: 4283.50, Weight: 0.8870, Threshold: 0.9020, Ceiling: 2609.0, Action: "CLAMP"},
	{RuleID: 43, StageTag: "config_042", MinPrimary: 32.00, MaxPrimary: 3691.00, Weight: 0.4380, Threshold: 0.4430, Ceiling: 2272.0, Action: "QUARANTINE"},
	{RuleID: 44, StageTag: "config_043", MinPrimary: 23.50, MaxPrimary: 1633.50, Weight: 0.9220, Threshold: 0.8070, Ceiling: 6630.0, Action: "DENY"},
	{RuleID: 45, StageTag: "config_044", MinPrimary: 23.00, MaxPrimary: 1040.00, Weight: 0.4720, Threshold: 0.3480, Ceiling: 6293.0, Action: "ALLOW"},
	{RuleID: 46, StageTag: "config_045", MinPrimary: 14.50, MaxPrimary: 3483.50, Weight: 0.9570, Threshold: 0.7120, Ceiling: 1151.0, Action: "CLAMP"},
	{RuleID: 47, StageTag: "config_046", MinPrimary: 14.00, MaxPrimary: 2890.00, Weight: 0.5070, Threshold: 0.2530, Ceiling: 814.0, Action: "QUARANTINE"},
	{RuleID: 48, StageTag: "config_047", MinPrimary: 5.50, MaxPrimary: 833.50, Weight: 0.9920, Threshold: 0.6180, Ceiling: 5173.0, Action: "DENY"},
}
