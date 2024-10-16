package v1

import (
	"path"

	"github.com/gin-gonic/gin"

	v1 "devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/api/audit/v1"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/audit"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/interception"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/GoCommon/rest/configuration_center"
)

// AuditLogger implements middleware.Middleware.
func (m *Middleware) AuditLogger() gin.HandlerFunc {
	return AuditLogger(m.auditLogger, m.configurationCenterDriven)
}

// AuditLogger 返回配置审计日志日志器的 gin 中间件
func AuditLogger(logger audit.Logger, configurationCenter configuration_center.Driven) gin.HandlerFunc {
	return func(c *gin.Context) {
		if logger == audit.Discard() {
			return
		}

		// get user from configuration center
		user, err := userFromContextWithClient(c, configurationCenter)
		if err != nil {
			c.Error(err)
			user = &configuration_center.User{ID: "unknown", Name: "Unknown"}
		}

		// create operator
		operator := &v1.Operator{
			Type:       v1.OperatorAuthenticatedUser,
			ID:         user.ID,
			Name:       user.Name,
			Department: auditDepartmentsFromUserParentDeps(user.ParentDeps),
			Agent:      audit.AgentFromRequest(c.Request),
		}

		// create new logger with operator
		logger := logger.WithOperator(operator)

		// save operator into context
		//  1. gin.Context
		//  2. http.Request.Context
		audit.SetCustomContext(c, logger)
		c.Request = c.Request.WithContext(audit.NewContext(c.Request.Context(), logger))

		c.Next()
	}
}

// auditDepartmentsFromUserParentDeps converts
// []configuration_center.DepartmentPath to []audit.Department.
func auditDepartmentsFromUserParentDeps(userParentDeps []configuration_center.DepartmentPath) (auditDepartments []v1.Department) {
	for _, userParentDep := range userParentDeps {
		var ids, names []string
		for _, d := range userParentDep {
			ids, names = append(ids, d.ID), append(names, d.Name)
		}

		auditDepartment := v1.Department{
			ID:   path.Join(ids...),
			Name: path.Join(names...),
		}

		auditDepartments = append(auditDepartments, auditDepartment)
	}
	return
}

// userFromContextWithClient returns user with it's name and the departments who
// belongs to.
func userFromContextWithClient(c *gin.Context, client configuration_center.Driven) (*configuration_center.User, error) {
	// get user id from context
	userID, err := interception.UserIDFromGinContext(c)
	if err != nil {
		return nil, err
	}

	// get the departments the user belongs to
	user, err := client.GetUser(c, userID, configuration_center.GetUserOptions{
		Fields: []configuration_center.Field{
			configuration_center.FieldName,
			configuration_center.FieldParentDeps,
		},
	})
	if err != nil {
		return nil, err
	}

	return user, nil
}
