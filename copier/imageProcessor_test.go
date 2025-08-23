package copier

import "testing"

func TestProcessor_ProcessImages(t *testing.T) {
	type args struct {
		csvFile string
	}
	tests := []struct {
		name string
		p    *Processor
		args args
	}{
		// TODO: Add test cases.
		{
			name: "test1",
			args: args{
				csvFile: "../imageFile2.csv",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Processor{}
			p.ProcessImages(tt.args.csvFile)
		})
	}
}
