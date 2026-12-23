package dto

// 标签相关请求参数（form tag 与路由参数绑定保持一致）
type CountTagRequest struct {
	Name  string `form:"name"`
	State uint8  `form:"state"`
}

type TagListRequest struct {
	Name  string `form:"name"`
	State uint8  `form:"state"`
}

type CreateTagRequest struct {
	Name      string `form:"name" binding:"required"`
	CreatedBy string `form:"created_by"`
	State     uint8  `form:"state"`
}

type UpdateTagRequest struct {
	ID         uint32 `form:"-"`
	Name       string `form:"name"`
	State      *uint8 `form:"state"`
	ModifiedBy string `form:"modified_by"`
}

type DeleteTagRequest struct {
	ID uint32 `form:"id"`
}
