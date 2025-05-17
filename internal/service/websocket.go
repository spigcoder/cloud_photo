package service

import (
	"context"
	v1 "dream_cloud_chart/api/go_web/v1"
	"dream_cloud_chart/internal/biz"
	"dream_cloud_chart/internal/conf"
	"dream_cloud_chart/internal/data/dal/model"
	"dream_cloud_chart/internal/pkg/authz"
	"dream_cloud_chart/pkg/common/constant"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"go.uber.org/zap"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/gin-gonic/gin"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/gorilla/websocket"
)

type WebSocketService struct {
	log     *log.Helper
	auth    *conf.Auth
	picture *biz.PictureUseCase
	user    *biz.SysUserUseCase

	rwLocker       sync.RWMutex // 读写锁 提高并发效率
	pictureEdit    sync.Map
	pictureSession map[int64]map[int64]*Node
}

func NewWebSocketService(picture *biz.PictureUseCase, logger log.Logger, user *biz.SysUserUseCase, auth *conf.Auth) *WebSocketService {
	return &WebSocketService{
		log:            log.NewHelper(log.With(logger, "module", "service/picture")),
		picture:        picture,
		user:           user,
		auth:           auth,
		rwLocker:       sync.RWMutex{},
		pictureSession: map[int64]map[int64]*Node{},
		pictureEdit:    sync.Map{},
	}
}

// Node 本核心在于形成userid和Node的映射关系
type Node struct {
	Conn *websocket.Conn
	//并行转串行 Conn是IO型数据 大量IO并行的话容易乱 串行数据就能保证数据顺序了
	DataQueue chan []byte
	// 该节点的用户信息
	User      *model.SysUser
	PictureId int64
	// 并发控制
	ctx    context.Context    // 控制协程生命周期
	cancel context.CancelFunc // 终止函数
}

// NewNode 创建新Node（工厂方法）
func NewNode(conn *websocket.Conn, user *model.SysUser, pictureId int64) *Node {
	ctx, cancel := context.WithCancel(context.Background())
	return &Node{
		Conn:      conn,
		User:      user,
		PictureId: pictureId,
		DataQueue: make(chan []byte), //无缓冲 减少内存占用
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (w *WebSocketService) Chat(c *gin.Context, writer http.ResponseWriter, request *http.Request) {
	w.log.Info("正在连接websocket")
	// 获取路径上的参数
	query := request.URL.Query()
	//role := query.Get("role")
	token := query.Get("token")
	pictureIds := query.Get("picture")
	// 校验用户权限
	claims, err := w.TokenValid(c, token, constant.SpaceRoleAdmin)
	if err != nil {
		return
	}
	pictureId, err := strconv.Atoi(pictureIds)
	if err != nil {
		return
	}
	// 创建并升级连接
	conn, err := (&websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}).Upgrade(writer, request, nil)
	if err != nil {
		w.log.Error("websocket upgrade failed", zap.Error(err))
		return
	}
	// 创建Node节点
	node := NewNode(conn, &model.SysUser{
		UID:      claims.UserID,
		Username: claims.Nickname,
		NickName: claims.Nickname,
	}, int64(pictureId))
	// 设置连接关闭处理器
	conn.SetCloseHandler(func(code int, text string) error {
		// 退出编辑模式
		w.handleExitEditMessage(nil, node)
		// 清理会话
		w.rwLocker.Lock()
		_, ok := w.pictureEdit.Load(node.PictureId)
		if ok {
			w.pictureEdit.Delete(node.PictureId)
		}
		if m, ok := w.pictureSession[node.PictureId]; ok {
			delete(m, node.User.UID)
		}
		w.rwLocker.Unlock()
		// 终止接收和发送协程
		node.cancel()
		w.log.Infof("%s %d用户会话已被清理", node.User.NickName, node.User.UID)
		return nil
	})
	// 添加节点
	// 读写锁防止并发问题
	w.rwLocker.Lock()
	nodes, ok := w.pictureSession[int64(pictureId)]
	if ok {
		nodes[claims.UserID] = node
		w.pictureSession[int64(pictureId)] = nodes
	} else {
		w.pictureSession[int64(pictureId)] = map[int64]*Node{
			claims.UserID: node,
		}
	}
	w.rwLocker.Unlock()
	// 启动发送和接收消息的协程 提高并发性能
	go w.SendProc(node)
	go w.RecProc(node)
	// 为其他在编辑的用户添加广播
	w.BroadCastToPicture(int64(pictureId), &v1.PictureTeamEditResponse{
		Message: fmt.Sprintf("%s加入编辑", claims.Nickname),
		Type:    constant.PICTURE_TEAM_MESSAGE_INFO,
		User: &v1.UserData{
			Nickname: claims.Nickname,
			Uid:      strconv.FormatInt(claims.UserID, 10),
		},
	}, node)
}

// BroadCastToPicture 对操作指定图片的所有用户进行广播
func (w *WebSocketService) BroadCastToPicture(pictureId int64, request *v1.PictureTeamEditResponse, n *Node) {
	nodes := w.pictureSession[pictureId]
	marshal, _ := protojson.Marshal(request)
	// 串行发送消息
	//for _, node := range nodes {
	//	node.DataQueue <- marshal
	//}
	// 并行发送消息
	var wg sync.WaitGroup
	for _, node := range nodes {
		//// 不给本人发送广播
		//if node.User.UID == n.User.UID {
		//	continue
		//}
		wg.Add(1)
		go func(n *Node) {
			defer wg.Done()
			select {
			case n.DataQueue <- marshal:
			case <-time.After(100 * time.Millisecond): // 超时保护
				w.log.Warn("broadcast timeout")
			}
		}(node)
	}
	wg.Wait()

}

// TokenValid token校验
func (w *WebSocketService) TokenValid(c *gin.Context, token, role string) (*authz.TokenClaims, error) {
	// 校验权限
	if role != constant.SpaceRoleEditor && role != constant.SpaceRoleAdmin {
		return nil, constant.ErrWebSocketNotAuth
	}
	// 校验token
	parse, err := jwt.ParseWithClaims(token, &authz.TokenClaims{}, func(token *jwt.Token) (interface{}, error) { return []byte(w.auth.User.UserSecretKey), nil })
	if err != nil {
		return nil, constant.ErrUserAccountHasException
	}
	return parse.Claims.(*authz.TokenClaims), nil
}

// SendProc 发送协程
func (w *WebSocketService) SendProc(node *Node) {
	for {
		select {
		case data := <-node.DataQueue:
			if err := node.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				w.log.Error("write message failed", zap.Error(err))
				node.cancel()
				return
			}
			//监听退出信号
		case <-node.ctx.Done():
			return
		}
	}
}

// RecProc 接收的协程 接收到数据后调度发送给需要接收的人
func (w *WebSocketService) RecProc(node *Node) {
	for {
		_, data, err := node.Conn.ReadMessage()
		if err != nil {
			w.log.Error("read message failed", err)
			return
		}
		//defer node.Conn.Close()
		w.dispatch(data, node)
	}
}

// dispatch 后端调度处理方便我们处理不同的类型数据
func (w *WebSocketService) dispatch(data []byte, node *Node) {
	// 解析data为PictureTeamEditResponse
	msg := new(v1.PictureTeamEditRequest)
	err := protojson.Unmarshal(data, msg)
	w.log.Info(string(data))
	w.log.Infof("msg=%v", msg)
	if err != nil {
		w.log.Info(data)
		w.log.Error("unmarshal json failed", err.Error())
		return
	}
	// 根据CMD 对逻辑进行处理
	switch msg.Type {
	case constant.PICTURE_TEAM_MESSAGE_ENTER_EDIT: // 进入编辑
		w.handleEnterEditMessage(msg, node)
	case constant.PICTURE_TEAM_MESSAGE_EXTI_EDIT: // 退出编辑
		w.handleExitEditMessage(msg, node)
	case constant.PICTURE_TEAM_MESSAGE_ACTION: // 执行操作
		w.handleEditActionMessage(msg, node)
	default:
		w.handleErrorMessage(msg, node)
	}
}

// 加入编辑
func (w *WebSocketService) handleEnterEditMessage(req *v1.PictureTeamEditRequest, node *Node) {
	_, ok := w.pictureEdit.Load(node.PictureId)
	if !ok { //没有用户编辑当前图片 则可以进入编辑
		w.pictureEdit.Store(node.PictureId, node.User.UID)
		PictureTeamEditResponse := &v1.PictureTeamEditResponse{
			Type:    constant.PICTURE_TEAM_MESSAGE_ENTER_EDIT,
			Message: fmt.Sprintf("%s进入编辑", node.User.NickName),
			User: &v1.UserData{
				Uid:      strconv.FormatInt(node.User.UID, 10),
				Nickname: node.User.NickName,
			},
		}
		w.BroadCastToPicture(node.PictureId, PictureTeamEditResponse, node)
	}
}

// 执行操作
func (w *WebSocketService) handleEditActionMessage(req *v1.PictureTeamEditRequest, node *Node) {
	find, ok := w.pictureEdit.Load(node.PictureId)
	if ok && find == node.User.UID {
		PictureTeamEditResponse := &v1.PictureTeamEditResponse{
			Type:       constant.PICTURE_TEAM_MESSAGE_ACTION,
			EditAction: req.EditAction,
			Message:    fmt.Sprintf("%s执行%s", node.User.NickName, req.EditAction),
			User: &v1.UserData{
				Uid:      strconv.FormatInt(node.User.UID, 10),
				Nickname: node.User.NickName,
			},
		}
		// 广播
		w.BroadCastToPicture(node.PictureId, PictureTeamEditResponse, node)
	}
}

// 退出编辑
func (w *WebSocketService) handleExitEditMessage(req *v1.PictureTeamEditRequest, node *Node) {
	find, ok := w.pictureEdit.Load(node.PictureId)
	if ok && find == node.User.UID { //  确认确实是当前用户
		w.pictureEdit.Delete(node.PictureId)
		PictureTeamEditResponse := &v1.PictureTeamEditResponse{
			Type:    constant.PICTURE_TEAM_MESSAGE_EXTI_EDIT,
			Message: fmt.Sprintf("%s退出编辑", node.User.NickName),
			User: &v1.UserData{
				Uid:      strconv.FormatInt(node.User.UID, 10),
				Nickname: node.User.NickName,
			},
		}
		// 广播
		w.BroadCastToPicture(node.PictureId, PictureTeamEditResponse, node)
	}
}

// 错误
func (w *WebSocketService) handleErrorMessage(req *v1.PictureTeamEditRequest, node *Node) {
	find, ok := w.pictureEdit.Load(node.PictureId)
	if ok && find == node.User.UID { //  确认确实是当前用户
		w.pictureEdit.Delete(node.PictureId)
		PictureTeamEditResponse := &v1.PictureTeamEditResponse{
			Type:    constant.PICTURE_TEAM_MESSAGE_ERROR,
			Message: fmt.Sprintf("出现错误"),
			User: &v1.UserData{
				Uid:      strconv.FormatInt(node.User.UID, 10),
				Nickname: node.User.NickName,
			},
		}
		// 广播
		w.BroadCastToPicture(node.PictureId, PictureTeamEditResponse, node)
	}
}
