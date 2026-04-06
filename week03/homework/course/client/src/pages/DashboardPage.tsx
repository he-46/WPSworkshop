import React, { useState, useEffect } from 'react'
import { Card, Row, Col, Typography, Spin } from 'antd'
import ReactECharts from 'echarts-for-react'
import {
  BookOutlined,
  UserOutlined,
  CheckCircleOutlined,
  RocketOutlined,
} from '@ant-design/icons'
import { coursesApi } from '../api/courses'
import { studentsApi } from '../api/students'

const { Title, Text } = Typography

const DashboardPage: React.FC = () => {
  const [loading, setLoading] = useState(true)
  const [stats, setStats] = useState({
    courseCount: 0,
    studentCount: 0,
    publishedRate: 0,
    activeRate: 0,
  })
  const [courseData, setCourseData] = useState<Array<{ name: string; value: number }>>([])
  const [studentStatusData, setStudentStatusData] = useState<Array<{ name: string; value: number }>>([])
  const [courseCategoryData, setCourseCategoryData] = useState<Array<{ name: string; value: number }>>([])

  const fetchDashboardData = async () => {
    setLoading(true)
    try {
      // 获取课程数据
      const coursesResponse = await coursesApi.getCourses({ page: 1, pageSize: 100 })
      const courses = coursesResponse.list
      
      // 获取学生数据
      const studentsResponse = await studentsApi.getStudents({ page: 1, pageSize: 100 })
      const students = studentsResponse.list

      // 计算统计数据
      const courseCount = courses.length
      const studentCount = students.length
      const publishedCount = courses.filter(c => c.status === 'published').length
      const publishedRate = courseCount > 0 ? Math.round((publishedCount / courseCount) * 100) : 0
      const activeCount = students.filter(s => s.status === 'active').length
      const activeRate = studentCount > 0 ? Math.round((activeCount / studentCount) * 100) : 0

      setStats({
        courseCount,
        studentCount,
        publishedRate,
        activeRate,
      })

      // 课程选课人数排行（取前10）
      const courseRanking = courses
        .sort((a, b) => b.student_count - a.student_count)
        .slice(0, 10)
        .map(course => ({
          name: course.name,
          value: course.student_count,
        }))
      setCourseData(courseRanking)

      // 学生状态分布
      const activeStudents = students.filter(s => s.status === 'active').length
      const inactiveStudents = students.filter(s => s.status === 'inactive').length
      setStudentStatusData([
        { name: '活跃', value: activeStudents },
        { name: '非活跃', value: inactiveStudents },
      ])

      // 课程分类分布
      const categoryMap = new Map<string, number>()
      courses.forEach(course => {
        const category = course.category || '未分类'
        categoryMap.set(category, (categoryMap.get(category) || 0) + 1)
      })
      const categoryData = Array.from(categoryMap.entries()).map(([name, value]) => ({
        name,
        value,
      }))
      setCourseCategoryData(categoryData)

    } catch (error) {
      console.error('获取仪表盘数据失败:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchDashboardData()
  }, [])

  const statsCards = [
    {
      title: '课程总数',
      value: stats.courseCount.toString(),
      icon: <BookOutlined className="text-blue-500" />,
      color: 'bg-blue-50',
    },
    {
      title: '学生总数',
      value: stats.studentCount.toString(),
      icon: <UserOutlined className="text-green-500" />,
      color: 'bg-green-50',
    },
    {
      title: '发布率',
      value: `${stats.publishedRate}%`,
      icon: <CheckCircleOutlined className="text-purple-500" />,
      color: 'bg-purple-50',
    },
    {
      title: '活跃率',
      value: `${stats.activeRate}%`,
      icon: <RocketOutlined className="text-orange-500" />,
      color: 'bg-orange-50',
    },
  ]

  // 课程选课人数柱状图配置
  const courseBarOption = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow'
      }
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: courseData.map(item => item.name),
      axisLabel: {
        rotate: 45,
        interval: 0
      }
    },
    yAxis: {
      type: 'value',
      name: '选课人数'
    },
    series: [{
      data: courseData.map(item => item.value),
      type: 'bar',
      itemStyle: {
        color: '#1890ff'
      },
      label: {
        show: true,
        position: 'top'
      }
    }]
  }

  // 学习活跃度折线图配置（模拟数据）
  const activityLineOption = {
    tooltip: {
      trigger: 'axis'
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
    },
    yAxis: {
      type: 'value',
      name: '活跃度'
    },
    series: [{
      name: '学习活跃度',
      type: 'line',
      smooth: true,
      data: [120, 132, 101, 134, 90, 230, 210],
      itemStyle: {
        color: '#52c41a'
      },
      areaStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [{
            offset: 0, color: 'rgba(82, 196, 26, 0.3)'
          }, {
            offset: 1, color: 'rgba(82, 196, 26, 0)'
          }]
        }
      }
    }]
  }

  // 学生状态饼图配置
  const studentPieOption = {
    tooltip: {
      trigger: 'item',
      formatter: '{a} <br/>{b}: {c} ({d}%)'
    },
    legend: {
      orient: 'vertical',
      left: 'left',
      top: 'center'
    },
    series: [{
      name: '学生状态',
      type: 'pie',
      radius: ['40%', '70%'],
      avoidLabelOverlap: false,
      itemStyle: {
        borderRadius: 10,
        borderColor: '#fff',
        borderWidth: 2
      },
      label: {
        show: false,
        position: 'center'
      },
      emphasis: {
        label: {
          show: true,
          fontSize: '16',
          fontWeight: 'bold'
        }
      },
      labelLine: {
        show: false
      },
      data: studentStatusData.map(item => ({
        name: item.name,
        value: item.value
      })),
      color: ['#52c41a', '#ff4d4f']
    }]
  }

  // 课程分类饼图配置
  const categoryPieOption = {
    tooltip: {
      trigger: 'item',
      formatter: '{a} <br/>{b}: {c} ({d}%)'
    },
    legend: {
      orient: 'vertical',
      right: 'right',
      top: 'center'
    },
    series: [{
      name: '课程分类',
      type: 'pie',
      radius: ['40%', '70%'],
      avoidLabelOverlap: false,
      itemStyle: {
        borderRadius: 10,
        borderColor: '#fff',
        borderWidth: 2
      },
      label: {
        show: false,
        position: 'center'
      },
      emphasis: {
        label: {
          show: true,
          fontSize: '16',
          fontWeight: 'bold'
        }
      },
      labelLine: {
        show: false
      },
      data: courseCategoryData.map(item => ({
        name: item.name,
        value: item.value
      })),
      color: ['#1890ff', '#13c2c2', '#52c41a', '#faad14', '#f759ab', '#722ed1']
    }]
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Spin size="large" tip="加载数据中..." />
      </div>
    )
  }

  return (
    <div>
      <Title level={3}>工作台</Title>
      <Text type="secondary">欢迎使用在线学习管理平台，以下是系统概览</Text>

      <Row gutter={[16, 16]} className="mt-6">
        {statsCards.map((stat, index) => (
          <Col xs={24} sm={12} lg={6} key={index}>
            <Card className={`${stat.color} border-0`}>
              <div className="flex items-center justify-between">
                <div>
                  <Text type="secondary" className="text-sm">
                    {stat.title}
                  </Text>
                  <div className="text-2xl font-bold mt-2">{stat.value}</div>
                </div>
                <div className="text-3xl">{stat.icon}</div>
              </div>
            </Card>
          </Col>
        ))}
      </Row>

      <Row gutter={[16, 16]} className="mt-6">
        <Col xs={24} lg={12}>
          <Card title="课程选课人数排行" className="h-full">
            <div className="h-64">
              <ReactECharts option={courseBarOption} style={{ height: '100%' }} />
            </div>
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="近7天学习活跃度" className="h-full">
            <div className="h-64">
              <ReactECharts option={activityLineOption} style={{ height: '100%' }} />
            </div>
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} className="mt-6">
        <Col xs={24} lg={12}>
          <Card title="学生状态分布" className="h-full">
            <div className="h-64">
              <ReactECharts option={studentPieOption} style={{ height: '100%' }} />
            </div>
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="课程分类分布" className="h-full">
            <div className="h-64">
              <ReactECharts option={categoryPieOption} style={{ height: '100%' }} />
            </div>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export default DashboardPage
