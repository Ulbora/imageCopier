package copier

import "testing"

func TestImageFile_CopyImage(t *testing.T) {
	type args struct {
		fromDir string
		toDir   string
		name    string
	}
	tests := []struct {
		name string
		i    *ImageFile
		args args
	}{
		// TODO: Add test cases.
		{
			name: "test1",
			args: args{
				fromDir: "../testImagesmod/testCategory/test1/",
				toDir:   "../wptestImagesmod/testCategory/test1/",
				name:    "BJ50_11.jpg",
			},
		},
		{
			name: "test2",
			args: args{
				fromDir: "../testImagesmod/testCategory/test1/",
				toDir:   "../wptestImagesmod/testCategory/test1/",
				name:    "BJ50_1.jpg",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := &ImageFile{}
			i.CopyImage(tt.args.fromDir, tt.args.toDir, tt.args.name)
		})
	}
}
