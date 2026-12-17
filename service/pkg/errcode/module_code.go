package errcode

var (
	ErrorGetTagListFail = NewError(20010001, "获取标签列表失败")
	ErrorCreateTagFail  = NewError(20010001, "创建标签失败")
	ErrorUpdateTagFail  = NewError(20010001, "更新标签失败")
	ErrorDeleteTagFail  = NewError(20010001, "删除标签失败")
	ErrorCountTagFail   = NewError(20010001, "统计标签失败")

	ErrorGetArticleFail     = NewError(20010001, "获取单个文章失败")
	ErrorGetArticlesFail    = NewError(20010001, "获取多个文章失败")
	ErrorCreateArticleFail  = NewError(20010001, "创建文章失败")
	ErrorUpdateArticleFail  = NewError(20010001, "更新文章失败")
	ErrorDeleteArticlesFail = NewError(20010001, "删除文章失败")

	ErrorUploadFileFail = NewError(20030001, "上传文件失败")
)
