package copier

import (
	"fmt"
	"io/ioutil"

	fr "github.com/Ulbora/FileReader"
)

// ImagerProcessor ImagerProcessor
type ImagerProcessor interface {
	ProcessImages(csvFile string)
}

// Processor Processor
type Processor struct {
}

// ProcessImages ProcessImages
func (p *Processor) ProcessImages(csvFile string) {
	var cr fr.CsvFileReader
	if csvFile != "" {
		sourceFile, err := ioutil.ReadFile(csvFile)
		fmt.Println("readFile err: ", err)
		rd := cr.GetNew()
		rec := rd.ReadCsvFile(sourceFile)
		fmt.Println("csv err: ", rec.CsvReadErr)
		fmt.Println("csv len: ", len(rec.CsvFileList))
		var rdr CvsFile
		ifr := rdr.New()
		irec := ifr.ReadImageNames(rec)
		var cimg ImageFile
		rir := cimg.New()
		for _, im := range *irec {
			rir.CopyImage(im.InputDir, im.OutputDir, im.ImageName)
		}
	}

}

// New New
func (p *Processor) New() ImagerProcessor {
	return p
}

//go mod init github.com/Ulbora/imageCopier
