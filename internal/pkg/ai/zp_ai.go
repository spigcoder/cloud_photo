package ai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"go.uber.org/zap"

	"github.com/sashabaranov/go-openai"
	"github.com/spf13/viper"
)

const (
	QuestionTest  = 0
	QuestionScore = 1
)

const AI_TEST_SCORING_SYSTEM_MESSAGE = "你是一位严谨的判题专家，我会给你如下信息：\n" +
	"```\n" +
	"应用名称，\n" +
	"【【【应用描述】】】，\n" +
	"题目和用户回答的列表：格式为 [{\"title\": \"题目\",\"answer\": \"用户回答\"}]\n" +
	"```\n" +
	"\n" +
	"请你根据上述信息，按照以下步骤来对用户进行评价：\n" +
	"1. 要求：需要给出一个明确的评价结果，包括评价名称（尽量简短）和评价描述（尽量详细，大于 200 字）\n" +
	"2. 严格按照下面的 json 格式输出评价名称和评价描述\n" +
	"```\n" +
	"{\"resultName\": \"评价名称\", \"resultDesc\": \"评价描述\"}\n" +
	"```\n" +
	"3. 返回格式必须为 JSON 对象"

const GENERATE_QUESTION_SYSTEM_MESSAGE_TEST = "应用名称，" +
	"\n" + "【【【应用描述】】】，\n" +
	"应用类型，\n" +
	"要生成的题目数，\n" +
	"每个题目的选项数\n" +
	"```\n" +
	"\n" +
	"请你根据上述信息，按照以下步骤来出题：\n" +
	"1. 要求：题目和选项尽可能地短，题目不要包含序号，每题的选项数以我提供的为主，题目不能重复,不得直接用上述信息作为的题目\n" +
	"2. 严格按照下面的 json 格式输出题目和选项\n" + "```\n" + "[{\"options\":[{\"value\":\"选项内容\",\"key\":\"A\",result\":\"A\"},{\"value\":\"\",\"key\":\"B\",result\":\"E\"}],\"title\":\"题目标题\"}]\n" + "```\n" + "title 是题目，options 是选项，每个选项的 key 按照英文字母序（比如 A、B、C、D）以此类推，value 是选项内容,result是选项对应的属性，每个题目必须要有属性，属性为大写英文字母即可,属性的种类与选项的种类相同。\n" + "3. 检查题目是否包含序号，若包含序号则去除序号\n" + "4. 返回的题目列表格式必须为 JSON 数组"

const GENERATE_QUESTION_SYSTEM_MESSAGE_SCORE = "应用名称，\n" +
	"【【【应用描述】】】，\n" +
	"应用类型，\n" +
	"要生成的题目数，\n" +
	"每个题目的选项数\n" +
	"```\n" + "n" +
	"请你根据上述信息，按照以下步骤来出题：\n" +
	"1. 要求：题目和选项尽可能地短，题目不要包含序号，每题的选项数以我提供的为主，题目不能重复,不得直接用上述信息作为的题目\n" +
	"2. 严格按照下面的 json 格式输出题目和选项\n" +
	"```\n" + "[{\"options\":[{\"value\":\"选项内容\",\"key\":\"A\",\"score\":10},{\"value\":\"\",\"key\":\"B\",\"score\":10}],\"title\":\"题目标题\"}]\n" +
	"```\n" +
	"title 是题目，options 是选项，每个选项的 key 按照英文字母序（比如 A、B、C、D）以此类推，value 是选项内容,score 是选项的分数，总分为100分，必须合理的分配每个题目的分数，让每个题目的分数总和为100分\n" +
	"3. 检查题目是否包含序号，若包含序号则去除序号\n" +
	"4. 返回的题目列表格式必须为 JSON 数组"

type removeAcceptHeaderRoundTrip struct{}

// RoundTrip 移除请求头中的Accept
func (s *removeAcceptHeaderRoundTrip) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	req.Header.Del("Accept")
	resp, err = http.DefaultTransport.RoundTrip(req)
	return
}

var APIKeys string

// ZPAIINit 智谱AI初始化
func ZPAIINit() error {
	APIKeys = viper.GetString("ai.ApiSecretKey")
	if APIKeys == "" {
		return errors.New("no API key found")
	}
	return nil
}

// ZPAIPost 获取问题
func ZPAIPost(questionType int64) error {
	var input string
	if questionType == QuestionTest {
		input = GENERATE_QUESTION_SYSTEM_MESSAGE_TEST
	} else if questionType == QuestionScore {
		input = GENERATE_QUESTION_SYSTEM_MESSAGE_SCORE
	}
	config := openai.DefaultConfig(APIKeys)
	config.BaseURL = "https://open.bigmodel.cn/api/paas/v4"
	config.HTTPClient.Transport = &removeAcceptHeaderRoundTrip{}
	withConfig := openai.NewClientWithConfig(config)
	stream, err := withConfig.CreateChatCompletionStream(context.Background(), openai.ChatCompletionRequest{
		Model: "glm-4",
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleUser, Content: input},
		},
	})
	if err != nil {
		zap.L().Error("fail to create chat completion stream", zap.Error(err))
		return err
	}
	defer stream.Close()
	fmt.Println(input)
	for {
		response, err := stream.Recv()
		if errors.Is(err, io.EOF) || err != nil {
			return err
		}
		content := response.Choices[0].Delta.Content
		fmt.Sprintf(content)
	}
}

// ZPAIGet 解决问题
func ZPAIGet() {

}
