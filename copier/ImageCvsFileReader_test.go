package copier

import (
	"fmt"
	"io/ioutil"
	"testing"

	fr "github.com/Ulbora/FileReader"
)

func TestCvsFile_ReadImageNames(t *testing.T) {
	var cr fr.CsvFileReader
	//sourceFile, err := ioutil.ReadFile("../full_file.csv")
	sourceFile, err := ioutil.ReadFile("../imageFile.csv")
	fmt.Println("readFile err: ", err)
	rd := cr.GetNew()
	rec := rd.ReadCsvFile(sourceFile)
	fmt.Println("csv err: ", rec.CsvReadErr)
	fmt.Println("csv len: ", len(rec.CsvFileList))
	type args struct {
		recs *fr.CsvFiles
	}
	tests := []struct {
		name  string
		p     *CvsFile
		args  args
		want  *[]ImageRecord
		want2 int
	}{
		// TODO: Add test cases.
		{
			name: "test2",
			args: args{
				recs: rec,
			},
			want2: 3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &CvsFile{}
			if got := p.ReadImageNames(tt.args.recs); len(*got) != tt.want2 {
				t.Errorf("CvsFile.ReadImageNames() = %v, want %v", got, tt.want)
			}
		})
	}
}
