package copier

// ImageCopier ImageCopier
type ImageCopier interface {
	CopyImage(fromDir string, toDir, name string)
}
