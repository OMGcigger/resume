import { useEffect, useState, useCallback } from 'react';
import { Card, Tag, Button, Row, Col, message, Typography, Space, Statistic, Empty, Badge } from 'antd';
import { EnvironmentOutlined, ClockCircleOutlined, SearchOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import api from '../api/request';

const { Title, Paragraph, Text } = Typography;

export default function Home() {
  const [list, setList] = useState([]);
  const [loading, setLoading] = useState(false);
  const [applying, setApplying] = useState(null);
  const navigate = useNavigate();
  const { isLoggedIn, isCandidate } = useAuth();

  const fetchList = useCallback(() => {
    setLoading(true);
    api.get('/positions?status=open')
      .then((res) => setList(res.data.list || []))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => { fetchList(); }, [fetchList]);

  const handleApply = async (positionId) => {
    if (!isLoggedIn) {
      message.warning('请先登录后再投递');
      navigate('/login?redirect=/');
      return;
    }
    setApplying(positionId);
    try {
      const res = await api.get('/my/resumes');
      const resumeList = res.data.list || [];
      if (resumeList.length === 0) {
        message.error('请先在个人中心上传简历');
        setApplying(null);
        return;
      }
      await api.post('/applications', { position_id: positionId, resume_id: resumeList[0].id });
      message.success('投递成功');
    } catch (e) {
      message.error(e.message);
    } finally {
      setApplying(null);
    }
  };

  return (
    <div style={{ maxWidth: 1100, margin: '0 auto', padding: '24px 16px' }}>
      {/* 顶部统计条 */}
      <div style={{ background: 'linear-gradient(135deg, #1677ff 0%, #4096ff 100%)', borderRadius: 12, padding: '28px 32px', marginBottom: 24, color: '#fff' }}>
        <Row gutter={48} align="middle">
          <Col flex="auto">
            <Title level={2} style={{ color: '#fff', margin: 0 }}>发现你的理想岗位</Title>
            <Paragraph style={{ color: 'rgba(255,255,255,0.8)', margin: '8px 0 0', fontSize: 15 }}>智能匹配，一键投递，AI 助力求职</Paragraph>
          </Col>
          <Col>
            <Row gutter={48}>
              <Col><Statistic title={<span style={{ color: 'rgba(255,255,255,0.7)' }}>开放岗位</span>} value={list.length} suffix="个" valueStyle={{ color: '#fff', fontSize: 32 }} /></Col>
            </Row>
          </Col>
        </Row>
      </div>

      {/* 岗位列表 */}
      <Row gutter={[16, 16]}>
        {list.length === 0 && !loading && (
          <Col span={24}>
            <Empty description="暂无开放岗位" style={{ padding: 60 }} />
          </Col>
        )}
        {list.map((item) => (
          <Col xs={24} sm={12} lg={8} key={item.id}>
            <Badge.Ribbon text="热招" color="red" style={{ display: list.indexOf(item) < 3 ? 'block' : 'none' }}>
              <Card
                hoverable
                loading={loading}
                style={{ height: '100%', borderRadius: 12 }}
                onClick={() => navigate(`/?id=${item.id}`)}
                actions={[
                  isLoggedIn && isCandidate ? (
                    <Button
                      type="primary"
                      block
                      loading={applying === item.id}
                      onClick={(e) => { e.stopPropagation(); handleApply(item.id); }}
                      style={{ borderRadius: 6, height: 36 }}
                    >
                      立即投递
                    </Button>
                  ) : !isLoggedIn ? (
                    <Button type="primary" block onClick={(e) => { e.stopPropagation(); navigate('/login?redirect=/'); }} style={{ borderRadius: 6, height: 36 }}>
                      登录后投递
                    </Button>
                  ) : null,
                ].filter(Boolean)}
            >
              <Title level={5} style={{ marginBottom: 12 }}>{item.title}</Title>
              <Paragraph type="secondary" ellipsis={{ rows: 2 }} style={{ marginBottom: 12, minHeight: 42 }}>
                {item.description}
              </Paragraph>
              <Space size={[4, 8]} wrap style={{ marginBottom: 12 }}>
                {item.requirements?.split(/[,，、\s]+/).filter(Boolean).slice(0, 4).map((tag, i) => (
                  <Tag key={i} color="blue" style={{ borderRadius: 4 }}>{tag}</Tag>
                ))}
              </Space>
              <div style={{ display: 'flex', justifyContent: 'space-between', color: '#999', fontSize: 12 }}>
                <span><ClockCircleOutlined style={{ marginRight: 4 }} />{item.created_at}</span>
                <Tag color="green" style={{ borderRadius: 4 }}>招聘中</Tag>
              </div>
            </Card>
            </Badge.Ribbon>
          </Col>
        ))}
      </Row>
    </div>
  );
}
