package model

import "testing"

func TestGPUCounterAggregation(t *testing.T) {
	total, by, ok := GPUCounterUsage([]NamedCounter{{"pid_100_luid_0x1_phys_0_eng_0_engtype_3D", 30}, {"pid_200_luid_0x1_phys_0_eng_0_engtype_3D", 40}, {"pid_100_luid_0x1_phys_0_eng_1_engtype_Copy", 50}})
	if !ok || total != 70 || by[100] != 50 || by[200] != 40 {
		t.Fatal(total, by, ok)
	}
	v, k := NetworkCounterRate([]NamedCounter{{"Adapter", 125}, {"_Total", 500}})
	if !k || v != 4000 {
		t.Fatal(v, k)
	}
}
