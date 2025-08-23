package copier

import (
	"fmt"
	"io"
	"os"
)

// ImageCopier ImageCopier
type ImageCopier interface {
	CopyImage(fromDir string, toDir, name string)
}

// ImageFile ImageFile
type ImageFile struct {
}

// CopyImage CopyImage
func (i *ImageFile) CopyImage(fromDir string, toDir, name string) {
	var ifile = fromDir + name
	var ofile = toDir + name
	srcFile, err := os.Open(ifile)
	if err == nil {
		defer srcFile.Close() // Ensure the source file is closed
		dstFile, err := os.Create(ofile)
		if err == nil {
			defer dstFile.Close() // Ensure the destination file is closed
			_, err = io.Copy(dstFile, srcFile)
			if err != nil {
				fmt.Printf("failed to copy file: %s error: %s", ofile, err)
			}

		} else {
			fmt.Printf("failed to create destination file: "+ofile+" %s", err)
		}
	} else {
		fmt.Println(ifile + "    not found")
	}

}

// New New
func (i *ImageFile) New() ImageCopier {
	return i
}
