package minimax

// https://www.minimaxi.com/document/guides/chat-model/V2?id=65e0736ab2845de20908e2dd

var ModelList = []string{
	// 语言模型
	"MiniMax-M3.1-Flash",
	"MiniMax-M3",
	// 图片模型（H3 系列走 OpenAI 兼容的 /v1/images/*）
	"MiniMax-H3-Image",
	"MiniMax-H3-Image-Highspeed",
	// 图片模型（历史接口 /v1/image_generation）
	"image-01",
	"image-01-live",
	// 语音模型
	"speech-2.8-hd",
	"speech-2.8-turbo",
	"speech-2.6-hd",
	"speech-2.6-turbo",
	"speech-02-hd",
	"speech-02-turbo",
}

var ChannelName = "minimax"
