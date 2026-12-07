package calculations

import "testing"

func BenchmarkAnnuity36Months(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := AnnuitySchedule(123456.78, 11.4, 36); err != nil {
			b.Fatal(err)
		}
	}
}
