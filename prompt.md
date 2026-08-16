# 项目：小型CRM系统API

从0做一个Go小型CRM系统API，用Gin和PostgreSQL实现，给销售团队维护客户和跟进过程。系统包含用户、角色、客户、联系人、跟进记录、标签和销售阶段。销售只能查看自己负责的客户，主管可以查看全部客户并分配负责人；支持按销售阶段、标签、负责人筛选客户，记录每次跟进内容和下次跟进时间，查看客户的完整跟进时间线，统计各阶段客户数量。代码按Go企业项目结构组织：cmd/api/main.go、cmd/migrate、internal/config、internal/model、internal/repository、internal/service、internal/handler、internal/middleware、internal/router、internal/pkg、migrations。权限校验放在middleware和service两层，客户数据查询统一限制数据范围，避免越权。
