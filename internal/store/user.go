package store

import (
	// pb "github.com/cq-z/void/universal/app/api/app"
	rxgo "github.com/reactivex/rxgo/v2"
)

type UserStore struct {
	// data        pb.UserSession // 当前数据
	data any
	eventStream chan rxgo.Item // 数据流通道
}

// NewUserStore 初始化
func NewUserStore() *UserStore {
	return &UserStore{
		eventStream: make(chan rxgo.Item),
	}
}

// SetUser 是核心方法：更新数据并“发射”事件
func (store *UserStore) SetUser(u pb.UserSession) {
	store.data = u
	// 将新的 User 对象包装为 rxgo.Item 发送出去
	store.eventStream <- rxgo.Of(u)
}

// GetStream 返回可观察对象，供外部订阅
func (store *UserStore) Observable() rxgo.Observable {
	return rxgo.FromChannel(store.eventStream)
}

// // 初始化仓库
// store := NewUserStore()
// 3. Subscription: 订阅变更
// 使用 DistinctUntilChanged 防止相同的数据重复触发更新
// observable := store.GetObservable().
// 	DistinctUntilChanged(func(_ context.Context, item interface{}) (interface{}, error) {
// 		// 定义“什么是不同”：这里我们用 UserID 和 UserName 的组合作为唯一键
// 		u := item.(User)
// 		return fmt.Sprintf("%d-%s", u.UserID, u.UserName), nil
// 	})
// // 启动观察者协程 (Consumer)
// go func() {
// 	for item := range observable.Observe() {
// 		if item.Error() {
// 			fmt.Println("Error:", item.Error())
// 			continue
// 		}

// 		// 获取变更后的 User 对象
// 		newUser := item.V.(User)
// 		fmt.Printf(">>> UI 更新检测: ID=%d, Name=%s\n", newUser.UserID, newUser.UserName)
// 	}
// }()
