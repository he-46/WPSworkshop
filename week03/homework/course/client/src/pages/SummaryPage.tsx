import React, { useState, useEffect } from 'react'
import { Card, Typography, Spin, Alert } from 'antd'
import ReactMarkdown from 'react-markdown'
import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter'
import { vscDarkPlus } from 'react-syntax-highlighter/dist/esm/styles/prism'
import { summaryApi } from '../api/summary'

const { Title } = Typography

const SummaryPage: React.FC = () => {
  const [markdownContent, setMarkdownContent] = useState<string>('')
  const [loading, setLoading] = useState<boolean>(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const fetchSummary = async () => {
      try {
        setLoading(true)
        setError(null)
        const content = await summaryApi.getProcessedSummary()
        setMarkdownContent(content)
      } catch (err) {
        console.error('加载学习总结失败:', err)
        setError('加载学习总结失败，请稍后重试')
        setMarkdownContent('# 学习总结\n\n暂时无法加载学习总结内容，请稍后重试。')
      } finally {
        setLoading(false)
      }
    }

    fetchSummary()
  }, [])

  const renderMarkdown = () => {
    if (loading) {
      return (
        <div className="flex justify-center items-center py-12">
          <Spin size="large" tip="加载学习总结中..." />
        </div>
      )
    }

    if (error) {
      return (
        <Alert
          message="加载失败"
          description={error}
          type="error"
          showIcon
          className="mb-4"
        />
      )
    }

    return (
      <ReactMarkdown
        components={{
          // 代码高亮
          code({ node, className, children, ...props }: any) {
            const match = /language-(\w+)/.exec(className || '')
            const isInline = !className || !match
            return !isInline && match ? (
              <SyntaxHighlighter
                style={vscDarkPlus}
                language={match[1]}
                PreTag="div"
                {...props}
              >
                {String(children).replace(/\n$/, '')}
              </SyntaxHighlighter>
            ) : (
              <code className={className} {...props}>
                {children}
              </code>
            )
          },
          // 图片处理
          img({ src, alt, ...props }: any) {
            return (
              <img
                src={src}
                alt={alt || '图片'}
                className="max-w-full h-auto rounded-lg shadow-md my-4"
                {...props}
              />
            )
          },
          // 标题样式
          h1: ({ node, ...props }: any) => <h1 className="text-3xl font-bold mt-8 mb-4" {...props} />,
          h2: ({ node, ...props }: any) => <h2 className="text-2xl font-bold mt-6 mb-3" {...props} />,
          h3: ({ node, ...props }: any) => <h3 className="text-xl font-bold mt-4 mb-2" {...props} />,
          h4: ({ node, ...props }: any) => <h4 className="text-lg font-bold mt-3 mb-2" {...props} />,
          // 段落样式
          p: ({ node, ...props }: any) => <p className="my-3 leading-relaxed" {...props} />,
          // 列表样式
          ul: ({ node, ...props }: any) => <ul className="my-3 ml-6 list-disc" {...props} />,
          ol: ({ node, ...props }: any) => <ol className="my-3 ml-6 list-decimal" {...props} />,
          li: ({ node, ...props }: any) => <li className="my-1" {...props} />,
          // 链接样式
          a: ({ node, ...props }: any) => <a className="text-blue-600 hover:text-blue-800 underline" {...props} />,
          // 引用样式
          blockquote: ({ node, ...props }: any) => (
            <blockquote className="border-l-4 border-gray-300 pl-4 italic my-4" {...props} />
          ),
        }}
      >
        {markdownContent}
      </ReactMarkdown>
    )
  }

  return (
    <div>
      <div className="mb-6">
        <Title level={3}>学习总结</Title>
        <Typography.Text type="secondary">
          这里是前端开发学习总结，使用 Markdown 格式展示
        </Typography.Text>
      </div>

      <Card>
        <div className="prose max-w-none">
          {renderMarkdown()}
        </div>
      </Card>

      <Card className="mt-6">
        <Title level={4}>技术栈总结</Title>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mt-4">
          <div className="p-4 bg-blue-50 rounded-lg">
            <div className="font-bold text-blue-700">React</div>
            <div className="text-sm text-gray-600 mt-1">组件化开发，Hooks API</div>
          </div>
          <div className="p-4 bg-green-50 rounded-lg">
            <div className="font-bold text-green-700">TypeScript</div>
            <div className="text-sm text-gray-600 mt-1">类型安全，提高代码质量</div>
          </div>
          <div className="p-4 bg-purple-50 rounded-lg">
            <div className="font-bold text-purple-700">Tailwind CSS</div>
            <div className="text-sm text-gray-600 mt-1">原子化 CSS，快速构建 UI</div>
          </div>
          <div className="p-4 bg-orange-50 rounded-lg">
            <div className="font-bold text-orange-700">Ant Design</div>
            <div className="text-sm text-gray-600 mt-1">企业级 UI 组件库</div>
          </div>
        </div>
      </Card>
    </div>
  )
}

export default SummaryPage
