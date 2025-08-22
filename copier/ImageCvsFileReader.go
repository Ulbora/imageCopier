package copier

import (
	"fmt"

	fr "github.com/Ulbora/FileReader"
)

// CvsFileReader CvsFileReader
type CvsFileReader interface {
	ReadImageNames(files *fr.CsvFiles) *[]ImageRecord
}

// ImageRecord ImageRecord
type ImageRecord struct {
	InputDir  string
	OutputDir string
	ImageName string
}

// CvsFile CvsFile
type CvsFile struct {
}

// ReadImageNames ReadImageNames
func (p *CvsFile) ReadImageNames(recs *fr.CsvFiles) *[]ImageRecord {
	var rtn []ImageRecord
	if recs != nil {
		fmt.Println("csv rec len: ", len(recs.CsvFileList))
		for i, cf := range recs.CsvFileList {
			if i == 0 {
				continue
			}
			fmt.Println("csv rec: ", cf)

			suc, newimg := p.parseRecord(cf)

			if suc {
				rtn = append(rtn, newimg)
			}

		}
	}

	return &rtn
}

func (p *CvsFile) parseRecord(cf []string) (bool, ImageRecord) {
	var rtn ImageRecord
	var suc = false
	if len(cf) > 0 {
		//var n = cf[0]
		rtn.InputDir = cf[0]
		rtn.OutputDir = cf[1]
		rtn.ImageName = cf[2]
		suc = true
	}
	return suc, rtn
}

// New New
func (p *CvsFile) New() CvsFileReader {
	return p
}
