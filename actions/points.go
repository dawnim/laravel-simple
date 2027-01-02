package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// 由发帖、回复或调整积分的事务调用。先锁用户，再更新积分并记账。
func RecordScore(ctx context.Context, bill *models.ScoreBill) (bool, error) {
	user := db.Table("users").WhereEq("id", bill.UserID)
	before, err := user.LockForUpdate().Value[int64](ctx, "score")
	if err != nil {
		return false, err
	}
	if bill.AdminID == 0 {
		bill.RequestID = fmt.Sprintf("%s:%d", bill.Kind, bill.ResourceID)
	} else {
		bill.RequestID = fmt.Sprintf("admin:%d:%s", bill.AdminID, bill.RequestID)
		prev, err := model.Query[models.ScoreBill]().WhereEq("request_id", bill.RequestID).First(ctx)
		if err == nil {
			if prev.UserID != bill.UserID || prev.Value != bill.Value || prev.Remark != bill.Remark {
				return false, web.Errorf(409, "请求号已使用")
			}
			*bill = prev
			return false, nil
		}
		if !db.IsNotFound(err) {
			return false, err
		}
	}
	if bill.Value < -before {
		return false, web.Errorf(422, "可用积分不足")
	}
	if bill.Value > (1<<53-1)-before {
		return false, web.Errorf(422, "积分超出上限")
	}
	bill.Before, bill.After, bill.CreatedAt = before, before+bill.Value, date.Now(ctx).Unix()
	if _, err := user.Update(ctx, db.Values{"score": bill.After}); err != nil {
		return false, err
	}
	if err := model.Create(ctx, bill); err != nil {
		return false, err
	}
	return true, Changed(ctx, "bbs.user.changed", bill.UserID, bill.UserID)
}
