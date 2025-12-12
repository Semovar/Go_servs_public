package middleware

import (
	"context"
	"net/http"
	"strings"
)

const RolesKey contextKey = "user_roles"

// RequireRole проверяет, что у пользователя есть хотя бы одна из требуемых ролей
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRoles := GetRoles(r.Context())
			
			// Если роли не установлены, проверяем заголовок X-User-Roles
			if len(userRoles) == 0 {
				rolesHeader := r.Header.Get("X-User-Roles")
				if rolesHeader != "" {
					userRoles = strings.Split(rolesHeader, ",")
					for i := range userRoles {
						userRoles[i] = strings.TrimSpace(userRoles[i])
					}
					// Сохраняем роли в контекст
					ctx := context.WithValue(r.Context(), RolesKey, userRoles)
					r = r.WithContext(ctx)
				}
			}
			
			// Проверяем наличие требуемой роли
			hasRole := false
			for _, requiredRole := range roles {
				for _, userRole := range userRoles {
					if strings.EqualFold(userRole, requiredRole) {
						hasRole = true
						break
					}
				}
				if hasRole {
					break
				}
			}
			
			if !hasRole {
				http.Error(w, "insufficient permissions", http.StatusForbidden)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// GetRoles извлекает роли из контекста
func GetRoles(ctx context.Context) []string {
	roles, ok := ctx.Value(RolesKey).([]string)
	if !ok {
		return []string{}
	}
	return roles
}

// SetRoles устанавливает роли в контекст
func SetRoles(ctx context.Context, roles []string) context.Context {
	return context.WithValue(ctx, RolesKey, roles)
}

