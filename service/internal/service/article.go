package service

import (
	"gin-web.github.com/internal/dao"
	"gin-web.github.com/internal/dto"
	"gin-web.github.com/internal/model"
	"gin-web.github.com/pkg/app"
)

func (svc *Service) GetArticle(param *dto.ArticleRequest) (*dto.Article, error) {
	article, err := svc.dao.GetArticle(param.ID, param.State)
	if err != nil {
		return nil, err
	}
	articleTag, err := svc.dao.GetArticleTagByAID(article.ID)
	if err != nil {
		return nil, err
	}

	tag, err := svc.dao.GetTag(articleTag.TagID, model.STATE_OPEN)
	if err != nil {
		return nil, err
	}

	return &dto.Article{
		ID:            article.ID,
		Title:         article.Title,
		Desc:          article.Desc,
		Content:       article.Content,
		CoverImageUrl: article.CoverImageUrl,
		State:         article.State,
		Tag:           &tag,
	}, nil
}

// GetArticleList 编排文章列表查询：先查总数与本页文章，再按本页文章 ID 批量补齐关联与标签，最后内存拼接。
// 结果集只由文章表分页决定：无标签文章照常输出，标签字段留空；
// 一篇文章有多个有效标签时，固定取 tag_id 最小的一个以保持接口兼容。
// model 层只负责各自表的单表查询，跨表编排与拼装统一放在 service 层。
func (svc *Service) GetArticleList(param *dto.ArticleListRequest, pager *app.Pager) ([]*dto.Article, int, error) {
	// --- 第 1 步：按相同筛选口径统计文章总数 ---
	articleCount, err := svc.dao.CountArticleListByTagID(param.TagID, param.State) // 查询符合条件的文章总数；取 err 判断是否失败
	if err != nil {                                                                // 统计失败
		return nil, 0, err // 中断请求，避免返回总数与列表不一致的数据
	} // 统计成功

	// --- 第 2 步：分页查询本页文章（tagID>0 时由文章表子查询完成标签过滤） ---
	articles, err := svc.dao.GetArticleListByTagID(param.TagID, param.State, pager.Page, pager.PageSize) // 查询本页文章；取 err 判断是否失败
	if err != nil {                                                                                      // 文章表查询失败
		return nil, 0, err // 直接向上返回错误
	} // 第 1 条业务 SQL 结束
	if len(articles) == 0 { // 本页没有文章（页码越界或该标签无有效文章）
		return []*dto.Article{}, articleCount, nil // 短路返回空数组而非 nil，不查关联表与标签表；总数仍照常返回
	} // 有文章则继续补齐标签

	// --- 第 3 步：收集本页文章 ID，批量查有效关联 ---
	articleIDs := make([]uint32, 0, len(articles)) // 预分配本页文章 ID 切片，容量为文章数
	for _, ar := range articles {                  // 遍历本页每篇文章
		articleIDs = append(articleIDs, ar.ID) // 收集文章 ID，用于批量 IN 查询
	} // 得到本页文章 ID 列表，长度不超过 pageSize（上限 100）
	articleTags, err := svc.dao.GetArticleTagListByAIDs(articleIDs) // 批量查本页文章的全部有效关联；取 err 判断是否失败
	if err != nil {                                                 // 关联表查询失败
		return nil, 0, err // 直接向上返回错误
	} // 第 2 条业务 SQL 结束；无关联的文章在此没有记录，但不会被删除

	// --- 第 4 步：对 tag_id 去重，批量查有效标签 ---
	tagIDs := make([]uint32, 0, len(articleTags))          // 存放去重后的标签 ID 列表
	seenTag := make(map[uint32]struct{}, len(articleTags)) // 用于去重的集合（空结构体不占内存）
	for _, at := range articleTags {                       // 遍历本页所有关联记录
		if _, ok := seenTag[at.TagID]; ok { // 如果该标签 ID 已出现过
			continue // 跳过重复标签 ID，避免同一个标签查多次
		} // 未出现过则继续记录
		seenTag[at.TagID] = struct{}{}    // 标记该标签 ID 已收集
		tagIDs = append(tagIDs, at.TagID) // 加入待查标签 ID 列表
	} // 得到去重后的 tagIDs
	var tags []model.TagBrief // 承接有效标签的 id/name
	if len(tagIDs) > 0 {      // 只有确实关联到标签时才查标签表
		tags, err = svc.dao.GetTagBriefsByIDs(tagIDs) // 批量查有效标签（已排除软删）；取 err 判断是否失败
		if err != nil {                               // 标签表查询失败
			return nil, 0, err // 直接向上返回错误
		} // 第 3 条业务 SQL 结束
	} // 无标签时跳过本次查询

	// --- 第 5 步：内存拼接，组装响应 DTO ---
	tagNames := make(map[uint32]string, len(tags)) // 构建 标签ID → 标签名称 的映射
	for _, t := range tags {                       // 遍历有效标签
		tagNames[t.ID] = t.Name // 记录标签名称，后续用它过滤失效关联并填充 TagName
	} // 映射构建完成

	firstTag := make(map[uint32]uint32, len(articles)) // 构建 文章ID → 最小有效标签ID 的映射
	for _, at := range articleTags {                   // 遍历本页所有关联记录
		if _, ok := tagNames[at.TagID]; !ok { // 关联指向的标签不在有效映射中（不存在或已软删）
			continue // 忽略该关联，继续看下一条
		} // 标签有效才参与候选
		if cur, exists := firstTag[at.ArticleID]; !exists || at.TagID < cur { // 该文章尚无标签，或当前 tag_id 更小
			firstTag[at.ArticleID] = at.TagID // 更新为该文章目前最小的有效 tag_id（与输入顺序无关）
		} // 否则保留更小的已有标签
	} // 每篇文章的最优选标签已确定

	articleList := make([]*dto.Article, 0, len(articles)) // 预分配响应切片，容量为本页文章数
	for _, ar := range articles {                         // 按文章表分页顺序逐条生成响应项
		item := &dto.Article{ // 先填充文章自身字段
			ID:            ar.ID,            // 文章 ID
			Title:         ar.Title,         // 文章标题
			Desc:          ar.Desc,          // 文章简介
			Content:       ar.Content,       // 文章正文
			CoverImageUrl: ar.CoverImageUrl, // 封面图地址
		} // 文章字段填充完毕
		if tid, ok := firstTag[ar.ID]; ok { // 如果该文章命中了有效标签
			item.Tag = &model.Tag{ // 构造响应中的标签对象
				Model: &model.Model{ID: tid}, // 填最小有效标签 ID
				Name:  tagNames[tid],         // 填对应标签名称
			} // 标签对象构造完毕
		} else { // 未命中有效标签（无关联、关联软删或标签软删）
			item.Tag = &model.Tag{Model: &model.Model{ID: 0}, Name: ""} // 留空，与原接口行为一致
		} // 标签字段处理完毕
		articleList = append(articleList, item) // 追加到响应切片
	} // 全部文章处理完毕
	return articleList, articleCount, nil // 返回本页文章列表、总数与 nil 错误
} // GetArticleList 结束

func (svc *Service) CreateArticle(param *dto.CreateArticleRequest) error {
	article, err := svc.dao.CreateArticle(&dao.Article{
		Title:         param.Title,
		Desc:          param.Desc,
		Content:       param.Content,
		CoverImageUrl: param.CoverImageUrl,
		State:         param.State,
		CreatedBy:     param.CreatedBy,
	})

	if err != nil {
		return err
	}

	err = svc.dao.CreateArticleTag(article.ID, param.TagID, param.CreatedBy)
	if err != nil {
		return err
	}
	return nil
}

func (svc *Service) UpdateArticle(param *dto.UpdateArticleRequest) error {
	err := svc.dao.UpdateArticle(&dao.Article{
		ID:            param.ID,
		Title:         param.Title,
		Desc:          param.Desc,
		Content:       param.Content,
		CoverImageUrl: param.CoverImageUrl,
		State:         param.State,
		ModifiedBy:    param.ModifiedBy,
	})

	if err != nil {
		return err
	}

	err = svc.dao.UpdateArticleTag(param.ID, param.TagID, param.ModifiedBy)
	if err != nil {
		return err
	}
	return nil
}

func (svc *Service) DeleteArticle(param *dto.DeleteArticleRequest) error {
	err := svc.dao.DeleteArticle(param.ID)
	if err != nil {
		return err
	}
	err = svc.dao.DeleteArticleTag(param.ID)
	if err != nil {
		return err
	}
	return nil
}
