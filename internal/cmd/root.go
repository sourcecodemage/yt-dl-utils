package cmd

type CLI struct {
	AppHomeDir              string
	CreateNFO               CreateNFOCmd               `cmd:"" help:"Create NFO files for videos and shows from info.json data."`
	DownloadVideos          DownloadVideosCmd          `cmd:"" help:"Download youtube videos and their metadata to the DstDir"`
	DownloadVideoMetadata   DownloadVideoMetadataCmd   `cmd:"" help:"Downloads youtube video metadata."`
	DownloadChannelMetadata DownloadChannelMetadataCmd `cmd:"" help:"Downloads youtube channel metadata."`
	Init                    InitCmd                    `cmd:"" help:"Initializes working directory and creates database"`
	Version                 VersionCmd                 `cmd:"" help:"Print the version."`
	RenameVideoFiles        RenameVideoFilesCmd        `cmd:"" help:"Rename video files according to standard format and metadata in info.json file."`
	Verbose                 bool                       `help:"Include debugging messages in output." default:"false" json:"verbose"`
}
