import { useState } from 'react';
import { Button, Form, Input, message, Typography } from 'antd';
import { UserOutlined, LockOutlined, FileTextOutlined } from '@ant-design/icons';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import api from '../api/request';

const { Title, Text } = Typography;

export default function Login() {
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { login } = useAuth();

  const onFinish = async (values) => {
    setLoading(true);
    try {
      const res = await api.post('/login', { ...values, role: 'candidate' });
      login(res.data.token, res.data.user_id, res.data.role);
      message.success('登录成功');
      const redirect = searchParams.get('redirect') || '/';
      navigate(redirect, { replace: true });
    } catch (e) {
      message.error(e.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ minHeight: '100vh', display: 'flex' }}>
      {/* 左侧品牌区 */}
      <div style={{ flex: 1, background: 'linear-gradient(135deg, #1677ff 0%, #0958d9 100%)', display: 'flex', flexDirection: 'column', justifyContent: 'center', alignItems: 'center', padding: 48 }}>
        <FileTextOutlined style={{ fontSize: 80, color: 'rgba(255,255,255,0.9)', marginBottom: 24 }} />
        <Title level={1} style={{ color: '#fff', marginBottom: 8 }}>聘GO</Title>
        <Text style={{ color: 'rgba(255,255,255,0.7)', fontSize: 16 }}>智能招聘平台 · 候选人端</Text>
        <div style={{ marginTop: 48, color: 'rgba(255,255,255,0.5)', fontSize: 13 }}>
          AI 驱动的简历解析与岗位匹配
        </div>
      </div>

      {/* 右侧登录区 */}
      <div style={{ flex: 1, display: 'flex', justifyContent: 'center', alignItems: 'center', background: '#fff', padding: 48 }}>
        <div style={{ width: 360 }}>
          <Title level={2} style={{ marginBottom: 4 }}>欢迎回来</Title>
          <Text type="secondary" style={{ marginBottom: 32, display: 'block' }}>登录你的候选人账号</Text>
          <Form onFinish={onFinish} layout="vertical" size="large">
            <Form.Item name="username" rules={[{ required: true, message: '请输入用户名' }]}>
              <Input prefix={<UserOutlined />} placeholder="用户名" />
            </Form.Item>
            <Form.Item name="password" rules={[{ required: true, message: '请输入密码' }]}>
              <Input.Password prefix={<LockOutlined />} placeholder="密码" />
            </Form.Item>
            <Form.Item style={{ marginTop: 32 }}>
              <Button type="primary" htmlType="submit" loading={loading} block style={{ height: 44, borderRadius: 8 }}>登录</Button>
            </Form.Item>
          </Form>
          <div style={{ textAlign: 'center' }}>
            <Text type="secondary">还没有账号？</Text>{' '}
            <a onClick={() => navigate('/register')} style={{ cursor: 'pointer' }}>立即注册</a>
          </div>
        </div>
      </div>
    </div>
  );
}
