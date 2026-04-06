import request from './request';

export interface SummaryResponse {
  code: number;
  msg: string;
  data: {
    content: string;
  };
}

class SummaryApi {
  /**
   * 获取学习总结内容
   */
  async getSummary(): Promise<SummaryResponse> {
    return request.get('/summary');
  }

  /**
   * 处理markdown中的图片路径
   * 将相对路径转换为完整的API路径
   */
  processImageUrls(markdown: string): string {
    // 处理图片路径: ![alt](path) -> ![alt](/api/static/path)
    return markdown.replace(
      /!\[([^\]]*)\]\(([^)]+)\)/g,
      (_match, alt, src) => {
        // 如果已经是绝对路径或完整URL，保持不变
        if (src.startsWith('http://') || src.startsWith('https://') || src.startsWith('/api/')) {
          return `![${alt}](${src})`;
        }
        // 相对路径转换为API路径
        return `![${alt}](/api/static/${src})`;
      }
    );
  }

  /**
   * 获取并处理学习总结内容
   */
  async getProcessedSummary(): Promise<string> {
    try {
      const response = await this.getSummary();
      if (response.code === 0 && response.data?.content) {
        return this.processImageUrls(response.data.content);
      }
      throw new Error(response.msg || '获取学习总结失败');
    } catch (error) {
      console.error('获取学习总结失败:', error);
      return '# 学习总结\n\n暂时无法加载学习总结内容，请稍后重试。';
    }
  }
}

export const summaryApi = new SummaryApi();
export default summaryApi;
