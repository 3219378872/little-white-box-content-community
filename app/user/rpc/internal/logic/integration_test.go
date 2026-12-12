//go:build integration

package logic

import (
	"os"
	"testing"

	"esx/app/user/rpc/internal/model"
	"esx/app/user/rpc/internal/svc"
	"esx/pkg/jwtx"
	"esx/pkg/outboxx"
	"esx/pkg/testutil"
	"esx/pkg/util"

	sqlx "esx/pkg/sqlstore"
)

var testEnv *testutil.TestEnv
var testSvcCtx *svc.ServiceContext

func TestMain(m *testing.M) {
	testEnv = testutil.SetupTestEnvM("xbh_user", testutil.SchemaPath("xbh_user.sql"))
	testSvcCtx = buildSvcCtx(testEnv)
	_ = util.InitSnowflake(1, 1)
	code := m.Run()
	testEnv.Close()
	os.Exit(code)
}

func buildSvcCtx(env *testutil.TestEnv) *svc.ServiceContext {
	conn := sqlx.NewSqlConnFromDB(env.DB)
	svcCtx := &svc.ServiceContext{
		DB:                 conn,
		UserProfileModel:   model.NewUserProfileModel(conn),
		UserFollowModel:    model.NewUserFollowModel(conn),
		UserFollowCommands: model.NewUserFollowCommandModel(conn, outboxx.NewSQLStore(conn)),
		UserTagModel:       model.NewUserTagModel(conn),
		Personalization:    model.NewPersonalizationPreferenceModel(conn),
		RedisClient:        env.Redis,
	}
	svcCtx.Config.JwtConfig = jwtx.JwtConfig{
		AccessSecret:  "integration-access-secret",
		AccessExpire:  1800,
		RefreshSecret: "integration-refresh-secret",
		RefreshExpire: 7 * 24 * 3600,
	}
	return svcCtx
}
