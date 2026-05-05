package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// AIProvider defines the supported AI providers.
type AIProvider string

const (
	ProviderDeepSeek AIProvider = "deepseek"
	ProviderTongyi   AIProvider = "tongyi"
)

// ---------- DeepSeek request/response types ----------

// DeepSeekRequest represents the request to DeepSeek API.
type DeepSeekRequest struct {
	Model    string            `json:"model"`
	Messages []DeepSeekMessage `json:"messages"`
}

// DeepSeekMessage represents a message in the DeepSeek conversation.
type DeepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// DeepSeekResponse represents the response from DeepSeek API.
type DeepSeekResponse struct {
	Choices []DeepSeekChoice `json:"choices"`
}

// DeepSeekChoice represents a choice in the DeepSeek response.
type DeepSeekChoice struct {
	Message DeepSeekMessage `json:"message"`
}

// ---------- Tongyi (通义千问) request/response types ----------

// TongyiRequest represents the request to Tongyi API.
type TongyiRequest struct {
	Model      string           `json:"model"`
	Input      TongyiInput      `json:"input"`
	Parameters TongyiParameters `json:"parameters"`
}

// TongyiInput represents the input messages for Tongyi.
type TongyiInput struct {
	Messages []TongyiMessage `json:"messages"`
}

// TongyiMessage represents a message in the Tongyi conversation.
type TongyiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// TongyiParameters represents parameters for Tongyi API.
type TongyiParameters struct {
	ResultFormat string `json:"result_format"`
}

// TongyiResponse represents the response from Tongyi API.
type TongyiResponse struct {
	Output TongyiOutput `json:"output"`
}

// TongyiOutput represents the output from Tongyi API.
type TongyiOutput struct {
	Text string `json:"text"`
}

// ---------- Common types ----------

// WordResult represents the structured result from AI word lookup.
type WordResult struct {
	Word       string   `json:"word"`
	Definition string   `json:"definition"`
	Examples   []string `json:"examples"`
}

// CallAI queries an AI provider for word definition and examples.
// Supported providers: "deepseek", "tongyi"
// If the provider is not supported or the API call fails, it falls back to built-in dictionary data.
func CallAI(word string, provider string) (*WordResult, error) {
	switch AIProvider(provider) {
	case ProviderDeepSeek:
		return callDeepSeek(word)
	case ProviderTongyi:
		return callTongyi(word)
	default:
		return getDictionaryResult(word)
	}
}

// callDeepSeek calls the DeepSeek API for word lookup.
func callDeepSeek(word string) (*WordResult, error) {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		return getDictionaryResult(word)
	}

	prompt := fmt.Sprintf(`You are an English learning assistant. For the word "%s", provide:
1. The definition in Chinese
2. 3 example sentences in English with Chinese translations

Respond in JSON format (ONLY output the JSON object, no other text):
{
  "word": "%s",
  "definition": "definition in Chinese",
  "examples": ["example 1 with Chinese translation", "example 2 with Chinese translation", "example 3 with Chinese translation"]
}`, word, word)

	reqBody := DeepSeekRequest{
		Model: "deepseek-chat",
		Messages: []DeepSeekMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return getDictionaryResult(word)
	}

	httpReq, err := http.NewRequest("POST", "https://api.deepseek.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return getDictionaryResult(word)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return getDictionaryResult(word)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return getDictionaryResult(word)
	}

	var aiResp DeepSeekResponse
	if err := json.Unmarshal(respBody, &aiResp); err != nil {
		return getDictionaryResult(word)
	}

	if len(aiResp.Choices) == 0 {
		return getDictionaryResult(word)
	}

	// Try to parse the AI response as JSON
	var result WordResult
	content := aiResp.Choices[0].Message.Content
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return getDictionaryResult(word)
	}

	result.Word = word
	return &result, nil
}

// callTongyi calls the Tongyi (通义千问) API for word lookup.
// Uses the OpenAI-compatible endpoint which Tongyi also supports.
func callTongyi(word string) (*WordResult, error) {
	apiKey := os.Getenv("TONGYI_API_KEY")
	if apiKey == "" {
		return getDictionaryResult(word)
	}

	prompt := fmt.Sprintf(`You are an English learning assistant. For the word "%s", provide:
1. The definition in Chinese
2. 3 example sentences in English with Chinese translations

Respond in JSON format (ONLY output the JSON object, no other text):
{
  "word": "%s",
  "definition": "definition in Chinese",
  "examples": ["example 1 with Chinese translation", "example 2 with Chinese translation", "example 3 with Chinese translation"]
}`, word, word)

	// Use OpenAI-compatible request format (supported by Tongyi)
	reqBody := DeepSeekRequest{
		Model: "qwen-turbo",
		Messages: []DeepSeekMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return getDictionaryResult(word)
	}

	// Use the OpenAI-compatible endpoint for Tongyi
	httpReq, err := http.NewRequest("POST", "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return getDictionaryResult(word)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return getDictionaryResult(word)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return getDictionaryResult(word)
	}

	// Parse using the same DeepSeek response structure (OpenAI-compatible)
	var aiResp DeepSeekResponse
	if err := json.Unmarshal(respBody, &aiResp); err != nil {
		return getDictionaryResult(word)
	}

	if len(aiResp.Choices) == 0 {
		return getDictionaryResult(word)
	}

	// Try to parse the AI response as JSON
	var result WordResult
	content := aiResp.Choices[0].Message.Content
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return getDictionaryResult(word)
	}

	result.Word = word
	return &result, nil
}

// getDictionaryResult returns real dictionary data for common English words.
func getDictionaryResult(word string) (*WordResult, error) {
	w := strings.ToLower(strings.TrimSpace(word))

	if result, ok := dictionary[w]; ok {
		return &WordResult{
			Word:       word,
			Definition: result.Definition,
			Examples:   result.Examples,
		}, nil
	}

	// For words not in the dictionary, provide a generic but useful response
	return &WordResult{
		Word:       word,
		Definition: word + ": 该单词不在内置词典中，请使用 DeepSeek 或通义千问查询以获取详细释义。",
		Examples: []string{
			"I need to look up the word '" + word + "' in the dictionary.",
			"Can you spell the word '" + word + "' for me?",
			"The word '" + word + "' is commonly used in English.",
		},
	}, nil
}

// DictionaryEntry stores the definition and examples for a word.
type DictionaryEntry struct {
	Definition string
	Examples   []string
}

// dictionary is a built-in dictionary of common English words with Chinese definitions.
var dictionary = map[string]DictionaryEntry{
	"hello": {
		Definition: "int. 你好；喂（用于问候、打招呼或引起注意）",
		Examples: []string{
			"Hello, how are you today? 你好，今天怎么样？",
			"Hello, nice to meet you! 你好，很高兴认识你！",
			"Hello, this is John speaking. 你好，我是约翰。",
		},
	},
	"apple": {
		Definition: "n. 苹果；苹果树",
		Examples: []string{
			"I eat an apple every morning. 我每天早上吃一个苹果。",
			"The apple tree in the garden is full of fruit. 花园里的苹果树结满了果实。",
			"An apple a day keeps the doctor away. 一天一苹果，医生远离我。",
		},
	},
	"book": {
		Definition: "n. 书，书籍；v. 预订，预约",
		Examples: []string{
			"I'm reading a very interesting book. 我正在读一本非常有趣的书。",
			"She booked a hotel room for the weekend. 她预订了一个周末的酒店房间。",
			"This book has helped me learn a lot. 这本书帮助我学到了很多。",
		},
	},
	"cat": {
		Definition: "n. 猫；猫科动物",
		Examples: []string{
			"The cat is sleeping on the sofa. 猫正在沙发上睡觉。",
			"My cat likes to play with a ball of yarn. 我的猫喜欢玩毛线球。",
			"A black cat crossed the street. 一只黑猫穿过了街道。",
		},
	},
	"dog": {
		Definition: "n. 狗；犬科动物",
		Examples: []string{
			"The dog is barking at the mailman. 狗正在对邮递员叫。",
			"My dog loves to go for walks in the park. 我的狗喜欢去公园散步。",
			"Dogs are known as man's best friend. 狗被称为人类最好的朋友。",
		},
	},
	"eat": {
		Definition: "v. 吃，进食",
		Examples: []string{
			"We eat dinner together every evening. 我们每天晚上一起吃晚餐。",
			"Would you like something to eat? 你想吃点什么吗？",
			"I usually eat breakfast at seven o'clock. 我通常七点吃早餐。",
		},
	},
	"food": {
		Definition: "n. 食物，食品",
		Examples: []string{
			"The food at this restaurant is delicious. 这家餐厅的食物很美味。",
			"We need to buy some food for the party. 我们需要为派对买些食物。",
			"Chinese food is popular all over the world. 中国菜在世界各地都很受欢迎。",
		},
	},
	"good": {
		Definition: "adj. 好的，优良的；n. 好处，利益",
		Examples: []string{
			"This is a very good book. 这是一本非常好的书。",
			"She did a good job on the project. 她在项目上做得很好。",
			"Exercise is good for your health. 锻炼对你的健康有好处。",
		},
	},
	"happy": {
		Definition: "adj. 快乐的，高兴的，幸福的",
		Examples: []string{
			"I'm very happy to see you. 我很高兴见到你。",
			"The children look happy playing in the park. 孩子们在公园里玩得很开心。",
			"Her happy smile brightened the room. 她快乐的笑容照亮了整个房间。",
		},
	},
	"house": {
		Definition: "n. 房子，住宅；v. 提供住所",
		Examples: []string{
			"They bought a new house last year. 他们去年买了一栋新房子。",
			"Our house has a beautiful garden. 我们的房子有一个漂亮的花园。",
			"He lives in a small house near the river. 他住在河边的一所小房子里。",
		},
	},
	"love": {
		Definition: "n. 爱，热爱；v. 爱，喜欢",
		Examples: []string{
			"I love my family very much. 我非常爱我的家人。",
			"She loves to read books in her free time. 她喜欢在空闲时间读书。",
			"Love is the most important thing in life. 爱是生活中最重要的事情。",
		},
	},
	"money": {
		Definition: "n. 钱，货币；财富",
		Examples: []string{
			"Money can't buy happiness. 金钱买不到幸福。",
			"He saved enough money to buy a car. 他存了足够的钱来买一辆车。",
			"I need to withdraw some money from the bank. 我需要从银行取一些钱。",
		},
	},
	"morning": {
		Definition: "n. 早晨，上午",
		Examples: []string{
			"Good morning! Did you sleep well? 早上好！你睡得好吗？",
			"I always exercise in the morning. 我总是在早上锻炼。",
			"The morning air is fresh and clean. 早晨的空气清新干净。",
		},
	},
	"name": {
		Definition: "n. 名字，名称；v. 命名，取名",
		Examples: []string{
			"My name is Li Ming. 我的名字是李明。",
			"What is the name of this street? 这条街叫什么名字？",
			"They named their daughter after her grandmother. 他们以祖母的名字给女儿取名。",
		},
	},
	"people": {
		Definition: "n. 人，人们；民族",
		Examples: []string{
			"Many people enjoy traveling during holidays. 很多人喜欢在假期旅行。",
			"The Chinese people are hardworking and friendly. 中国人民勤劳友好。",
			"There are many people in the park today. 今天公园里有很多人。",
		},
	},
	"school": {
		Definition: "n. 学校；上学；学派",
		Examples: []string{
			"The children go to school by bus. 孩子们乘公交车去上学。",
			"Our school has a large library. 我们学校有一个大型图书馆。",
			"School starts at eight o'clock in the morning. 学校早上八点开始上课。",
		},
	},
	"student": {
		Definition: "n. 学生；学者",
		Examples: []string{
			"She is a good student in her class. 她是班上的好学生。",
			"The students are preparing for the exam. 学生们正在准备考试。",
			"He is a student of English literature. 他是一名英国文学专业的学生。",
		},
	},
	"teacher": {
		Definition: "n. 老师，教师",
		Examples: []string{
			"Our English teacher is very kind. 我们的英语老师非常和蔼。",
			"The teacher explained the lesson clearly. 老师清楚地讲解了这节课。",
			"A good teacher inspires students to learn. 好老师能激励学生学习。",
		},
	},
	"time": {
		Definition: "n. 时间；时候；次数；倍",
		Examples: []string{
			"What time is it now? 现在几点了？",
			"Time flies when you're having fun. 快乐时光总是过得很快。",
			"I don't have enough time to finish the work. 我没有足够的时间完成工作。",
		},
	},
	"water": {
		Definition: "n. 水；v. 浇水",
		Examples: []string{
			"I drink eight glasses of water every day. 我每天喝八杯水。",
			"Please water the flowers in the garden. 请给花园里的花浇水。",
			"Clean water is essential for good health. 干净的水对健康至关重要。",
		},
	},
	"weather": {
		Definition: "n. 天气，气象",
		Examples: []string{
			"The weather is beautiful today. 今天天气很好。",
			"What's the weather like in your city? 你所在的城市天气怎么样？",
			"The weather forecast says it will rain tomorrow. 天气预报说明天会下雨。",
		},
	},
	"work": {
		Definition: "n. 工作；作品；v. 工作；运转",
		Examples: []string{
			"I go to work at nine o'clock. 我九点去上班。",
			"Hard work leads to success. 努力工作带来成功。",
			"This machine doesn't work properly. 这台机器运转不正常。",
		},
	},
	"world": {
		Definition: "n. 世界；地球；领域",
		Examples: []string{
			"I want to travel around the world. 我想环游世界。",
			"The world is becoming more connected. 世界正变得越来越互联。",
			"She is known all over the world. 她闻名全世界。",
		},
	},
	"year": {
		Definition: "n. 年；年份；岁",
		Examples: []string{
			"Happy New Year! 新年快乐！",
			"I graduated last year. 我去年毕业了。",
			"She is ten years old. 她十岁了。",
		},
	},
	"beautiful": {
		Definition: "adj. 美丽的，漂亮的；出色的",
		Examples: []string{
			"The sunset is very beautiful. 日落非常美丽。",
			"She has a beautiful smile. 她有美丽的笑容。",
			"This is a beautiful painting. 这是一幅美丽的画。",
		},
	},
	"big": {
		Definition: "adj. 大的；重要的；大规模的",
		Examples: []string{
			"They live in a big house. 他们住在一所大房子里。",
			"I have a big problem to solve. 我有一个大问题要解决。",
			"The company made a big profit this year. 公司今年获得了巨大的利润。",
		},
	},
	"small": {
		Definition: "adj. 小的；少的；不重要的",
		Examples: []string{
			"The kitten is very small. 这只小猫非常小。",
			"She lives in a small town. 她住在一个小镇上。",
			"Even small changes can make a big difference. 即使是小的改变也能产生大的影响。",
		},
	},
	"friend": {
		Definition: "n. 朋友，友人",
		Examples: []string{
			"She is my best friend. 她是我最好的朋友。",
			"Making new friends is easy when you're friendly. 当你友好时，交新朋友很容易。",
			"A true friend is always there for you. 真正的朋友永远在你身边。",
		},
	},
	"family": {
		Definition: "n. 家庭；家人；家族",
		Examples: []string{
			"Family is very important to me. 家庭对我来说非常重要。",
			"There are five people in my family. 我家有五口人。",
			"We spend time with our family during the holidays. 我们在假期和家人一起度过。",
		},
	},
	"study": {
		Definition: "v. 学习，研究；n. 学习，研究；书房",
		Examples: []string{
			"I need to study for the exam. 我需要为考试而学习。",
			"She studies English every day. 她每天学习英语。",
			"He is in his study reading books. 他在书房里看书。",
		},
	},
	"english": {
		Definition: "n. 英语；adj. 英国的，英语的",
		Examples: []string{
			"I am learning English. 我正在学习英语。",
			"She speaks English very well. 她英语说得很好。",
			"English is an international language. 英语是一门国际语言。",
		},
	},
	"run": {
		Definition: "v. 跑，奔跑；经营；运转",
		Examples: []string{
			"He runs every morning to stay healthy. 他每天早上跑步保持健康。",
			"She runs her own business. 她经营自己的生意。",
			"The engine is running smoothly. 发动机运转平稳。",
		},
	},
	"read": {
		Definition: "v. 阅读，读；朗读",
		Examples: []string{
			"I like to read books before bed. 我喜欢在睡前看书。",
			"She reads the newspaper every morning. 她每天早上看报纸。",
			"Can you read this sentence for me? 你能为我读一下这个句子吗？",
		},
	},
	"write": {
		Definition: "v. 写，书写；写作",
		Examples: []string{
			"Please write your name on the paper. 请在纸上写下你的名字。",
			"She writes articles for a magazine. 她为一家杂志写文章。",
			"I write in my diary every night. 我每天晚上写日记。",
		},
	},
	"speak": {
		Definition: "v. 说，说话；讲（某种语言）",
		Examples: []string{
			"Can you speak English? 你会说英语吗？",
			"Please speak more slowly. 请说慢一点。",
			"She spoke to the manager about the problem. 她就这个问题和经理谈了。",
		},
	},
	"listen": {
		Definition: "v. 听，倾听；听从",
		Examples: []string{
			"Listen carefully to the teacher. 仔细听老师讲。",
			"I like to listen to music while working. 我喜欢在工作时听音乐。",
			"You should listen to your parents' advice. 你应该听父母的建议。",
		},
	},
	"think": {
		Definition: "v. 想，思考；认为",
		Examples: []string{
			"I think this is a good idea. 我认为这是个好主意。",
			"Think before you speak. 三思而后行。",
			"What do you think about the movie? 你觉得这部电影怎么样？",
		},
	},
	"help": {
		Definition: "v. 帮助，援助；n. 帮助，援助",
		Examples: []string{
			"Can you help me with this problem? 你能帮我解决这个问题吗？",
			"Thank you for your help. 谢谢你的帮助。",
			"She always helps others in need. 她总是帮助有需要的人。",
		},
	},
	"thank": {
		Definition: "v. 感谢，谢谢；n. 感谢（常用复数）",
		Examples: []string{
			"Thank you very much! 非常感谢你！",
			"I want to thank everyone for their support. 我想感谢每个人的支持。",
			"Thanks for your help! 谢谢你的帮助！",
		},
	},
	"please": {
		Definition: "adv. 请；v. 使高兴，使满意",
		Examples: []string{
			"Please sit down. 请坐。",
			"Please pass me the salt. 请把盐递给我。",
			"Please come in and make yourself at home. 请进，别客气。",
		},
	},
	"sorry": {
		Definition: "adj. 抱歉的，难过的；对不起",
		Examples: []string{
			"I'm sorry for being late. 对不起，我迟到了。",
			"I'm sorry to hear that. 听到这个我很难过。",
			"Sorry, I didn't mean to hurt you. 对不起，我不是故意伤害你的。",
		},
	},
	"yes": {
		Definition: "adv. 是，是的；n. 肯定回答",
		Examples: []string{
			"Yes, I understand. 是的，我明白了。",
			"She said yes to the proposal. 她同意了提议。",
			"Yes, please. 是的，请。",
		},
	},
	"no": {
		Definition: "adv. 不，不是；adj. 没有的；n. 否定回答",
		Examples: []string{
			"No, thank you. 不，谢谢。",
			"There is no water left. 没有水了。",
			"He said no to the invitation. 他拒绝了邀请。",
		},
	},
	"go": {
		Definition: "v. 去，走；进行；变得",
		Examples: []string{
			"Let's go to the park. 我们去公园吧。",
			"I go to school by bike. 我骑自行车去上学。",
			"The meeting went well. 会议进行得很顺利。",
		},
	},
	"come": {
		Definition: "v. 来，来到；出现",
		Examples: []string{
			"Come here, please. 请过来。",
			"She came to the party with her friend. 她和朋友一起来参加派对。",
			"Spring has come. 春天来了。",
		},
	},
	"see": {
		Definition: "v. 看见；理解；会见",
		Examples: []string{
			"I can see a bird in the tree. 我能看到树上有一只鸟。",
			"I see what you mean. 我明白你的意思了。",
			"Nice to see you again! 很高兴再次见到你！",
		},
	},
	"know": {
		Definition: "v. 知道；认识；了解",
		Examples: []string{
			"Do you know the answer? 你知道答案吗？",
			"I know him very well. 我很了解他。",
			"Knowing English is very useful. 懂英语非常有用。",
		},
	},
	"make": {
		Definition: "v. 做，制造；使；成为",
		Examples: []string{
			"She makes her own clothes. 她自己做衣服。",
			"Can you make a cake for the party? 你能为派对做一个蛋糕吗？",
			"Hard work makes success possible. 努力工作使成功成为可能。",
		},
	},
	"take": {
		Definition: "v. 拿，取；花费；乘坐",
		Examples: []string{
			"Please take a seat. 请坐。",
			"It takes two hours to get there. 到那里需要两个小时。",
			"I take the bus to work. 我乘公交车上班。",
		},
	},
	"give": {
		Definition: "v. 给，给予；赠送",
		Examples: []string{
			"Can you give me a hand? 你能帮我一下吗？",
			"She gave him a birthday present. 她给了他一份生日礼物。",
			"Give me a call when you arrive. 你到了给我打个电话。",
		},
	},
	"use": {
		Definition: "v. 使用，利用；n. 用途，使用",
		Examples: []string{
			"Can I use your phone? 我可以用一下你的电话吗？",
			"This tool has many uses. 这个工具有很多用途。",
			"It's no use crying over spilt milk. 覆水难收。",
		},
	},
	"want": {
		Definition: "v. 要，想要；需要",
		Examples: []string{
			"What do you want to eat? 你想吃什么？",
			"I want to learn English well. 我想学好英语。",
			"She wants a new computer. 她想要一台新电脑。",
		},
	},
	"need": {
		Definition: "v. 需要；n. 需要，需求",
		Examples: []string{
			"I need your help. 我需要你的帮助。",
			"Plants need water and sunlight to grow. 植物需要水和阳光才能生长。",
			"There is a great need for English teachers. 对英语教师的需求很大。",
		},
	},
	"like": {
		Definition: "v. 喜欢；prep. 像，如同",
		Examples: []string{
			"I like reading books. 我喜欢读书。",
			"What is the weather like today? 今天天气怎么样？",
			"She looks like her mother. 她看起来像她妈妈。",
		},
	},
	"can": {
		Definition: "modal v. 能，会；可以；n. 罐头",
		Examples: []string{
			"I can swim. 我会游泳。",
			"Can you help me? 你能帮我吗？",
			"You can do it if you try. 如果你尝试，你就能做到。",
		},
	},
	"will": {
		Definition: "modal v. 将，会；愿意；n. 意志，意愿",
		Examples: []string{
			"I will call you tomorrow. 我明天会给你打电话。",
			"Where will you go for vacation? 你假期要去哪里？",
			"Where there is a will, there is a way. 有志者事竟成。",
		},
	},
	"should": {
		Definition: "modal v. 应该，应当",
		Examples: []string{
			"You should study harder. 你应该更努力学习。",
			"We should help each other. 我们应该互相帮助。",
			"Children should listen to their parents. 孩子应该听父母的话。",
		},
	},
	"great": {
		Definition: "adj. 伟大的；很好的；大的",
		Examples: []string{
			"That's a great idea! 那是个好主意！",
			"China is a great country. 中国是一个伟大的国家。",
			"We had a great time at the party. 我们在派对上玩得很开心。",
		},
	},
	"interesting": {
		Definition: "adj. 有趣的，引人入胜的",
		Examples: []string{
			"This book is very interesting. 这本书非常有趣。",
			"I find history very interesting. 我觉得历史很有趣。",
			"That's an interesting question. 那是个有趣的问题。",
		},
	},
	"difficult": {
		Definition: "adj. 困难的，艰难的",
		Examples: []string{
			"English is not difficult if you practice every day. 如果你每天练习，英语并不难。",
			"This math problem is very difficult. 这道数学题很难。",
			"Don't give up when things get difficult. 事情变得困难时不要放弃。",
		},
	},
	"easy": {
		Definition: "adj. 容易的，简单的；舒适的",
		Examples: []string{
			"This exercise is very easy. 这个练习非常简单。",
			"Take it easy and relax. 放轻松，别紧张。",
			"Learning with the right method is easy. 用正确的方法学习很容易。",
		},
	},
	"important": {
		Definition: "adj. 重要的，有重大影响的",
		Examples: []string{
			"Education is very important. 教育非常重要。",
			"This is an important meeting. 这是一个重要的会议。",
			"It's important to be on time. 准时很重要。",
		},
	},
	"different": {
		Definition: "adj. 不同的，有差异的",
		Examples: []string{
			"We have different opinions. 我们有不同的意见。",
			"This book is different from that one. 这本书和那本书不同。",
			"People from different cultures have different customs. 来自不同文化的人有不同的习俗。",
		},
	},
	"first": {
		Definition: "adj. 第一的；adv. 首先；n. 第一个",
		Examples: []string{
			"This is my first time in China. 这是我第一次来中国。",
			"First, let me introduce myself. 首先，让我自我介绍一下。",
			"She was the first to arrive. 她是第一个到的。",
		},
	},
	"last": {
		Definition: "adj. 最后的；adv. 最后；v. 持续",
		Examples: []string{
			"This is the last chance. 这是最后一次机会。",
			"He was the last person to leave. 他是最后一个离开的人。",
			"The meeting lasted for two hours. 会议持续了两个小时。",
		},
	},
	"new": {
		Definition: "adj. 新的；新鲜的；不熟悉的",
		Examples: []string{
			"I bought a new phone. 我买了一部新手机。",
			"Happy New Year! 新年快乐！",
			"Learning new words is fun. 学习新单词很有趣。",
		},
	},
	"old": {
		Definition: "adj. 老的；旧的；……岁的",
		Examples: []string{
			"This is an old building. 这是一栋老建筑。",
			"How old are you? 你多大了？",
			"My grandmother is very old. 我的祖母年纪很大了。",
		},
	},
	"young": {
		Definition: "adj. 年轻的，年纪小的",
		Examples: []string{
			"She is a young teacher. 她是一位年轻的老师。",
			"Young people love technology. 年轻人热爱科技。",
			"He is too young to go to school. 他太小了，还不能上学。",
		},
	},
	"many": {
		Definition: "adj. 许多的，多的；pron. 许多人/物",
		Examples: []string{
			"There are many books in the library. 图书馆里有很多书。",
			"How many people are coming? 有多少人要来？",
			"Many students like this teacher. 很多学生喜欢这位老师。",
		},
	},
	"some": {
		Definition: "adj. 一些，若干；pron. 一些，若干",
		Examples: []string{
			"I have some questions. 我有一些问题。",
			"Would you like some tea? 你想喝点茶吗？",
			"Some people prefer coffee. 有些人更喜欢咖啡。",
		},
	},
	"every": {
		Definition: "adj. 每一的，每个的；每隔",
		Examples: []string{
			"I exercise every day. 我每天锻炼。",
			"Every student must finish the homework. 每个学生都必须完成作业。",
			"We meet every week. 我们每周见面。",
		},
	},
	"all": {
		Definition: "adj. 所有的；adv. 完全地；pron. 全部",
		Examples: []string{
			"All students passed the exam. 所有学生都通过了考试。",
			"It's all right. 没关系。",
			"All of us enjoy the party. 我们所有人都喜欢这个派对。",
		},
	},
	"very": {
		Definition: "adv. 很，非常；adj. 正是的，恰好的",
		Examples: []string{
			"Thank you very much. 非常感谢你。",
			"This is a very good book. 这是一本非常好的书。",
			"I'm very happy to meet you. 我很高兴见到你。",
		},
	},
	"also": {
		Definition: "adv. 也，同样；而且",
		Examples: []string{
			"I also like playing basketball. 我也喜欢打篮球。",
			"She is also a student. 她也是一名学生。",
			"He also wants to go. 他也想去。",
		},
	},
	"too": {
		Definition: "adv. 也；太，过于",
		Examples: []string{
			"I want to go too. 我也想去。",
			"This coffee is too hot. 这咖啡太烫了。",
			"The bag is too heavy for me. 这个包对我来说太重了。",
		},
	},
	"always": {
		Definition: "adv. 总是，一直；永远",
		Examples: []string{
			"She always gets up early. 她总是早起。",
			"I will always love you. 我会永远爱你。",
			"The sun always rises in the east. 太阳总是从东方升起。",
		},
	},
	"never": {
		Definition: "adv. 从不，绝不；从来没有",
		Examples: []string{
			"I never give up. 我从不放弃。",
			"She has never been to China. 她从未去过中国。",
			"It's never too late to learn. 学习永远不嫌晚。",
		},
	},
	"often": {
		Definition: "adv. 经常，常常",
		Examples: []string{
			"I often go to the library. 我经常去图书馆。",
			"How often do you exercise? 你多久锻炼一次？",
			"She often visits her grandparents. 她经常去看望祖父母。",
		},
	},
	"usually": {
		Definition: "adv. 通常，经常",
		Examples: []string{
			"I usually get up at six o'clock. 我通常六点起床。",
			"She usually takes the bus to school. 她通常乘公交车去上学。",
			"We usually have dinner together. 我们通常一起吃晚餐。",
		},
	},
}
