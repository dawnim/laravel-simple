package models

type ScoreBill Bill

type Bill struct {
	ID         int64  `json:"id"`
	UserID     int64  `json:"user_id,omitzero"`
	AdminID    int64  `json:"admin_id,omitzero"`
	Kind       string `json:"kind"`
	ResourceID int64  `json:"resource_id,omitzero"`
	RequestID  string `json:"-"`
	Before     int64  `json:"before"`
	Value      int64  `json:"value"`
	After      int64  `json:"after"`
	Remark     string `json:"remark,omitzero"`
	CreatedAt  int64  `json:"created_at"`
}
