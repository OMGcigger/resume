import { useState } from 'react';
import { Button, Form, Input, message, Typography } from 'antd';
import { UserOutlined, LockOutlined, TeamOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import api from '../api/request';

const { Title, Text } = Typography;

export default function Login() {
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();
  const { login } = useAuth();

  const onFinish = async (values) => {
    setLoading(true);
    try {
      const res = await api.post('/login', { ...values, role: 'hr' });
      login(res.data.token, res.data.user_id, res.data.role);
      message.success('登录成功');
      navigate('/', { replace: true });
    } catch (e) {
      message.error(e.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ minHeight: '100vh', display: 'flex' }}>
      <div style={{ flex: 1, background: 'linear-gradient(135deg, #722ed1 0%, #531dab 100%)', display: 'flex', flexDirection: 'column', justifyContent: 'center', alignItems: 'center', padding: 48 }}>
        <TeamOutlined style={{ fontSize: 80, color: 'rgba(255,255,255,0.9)', marginBottom: 24 }} />
        <Title level={1} style={{ color: '#fff', marginBottom: 8 }}>聘GO</Title>
        <Text style={{ color: 'rgba(255,255,255,0.7)', fontSize: 16 }}>智能招聘平台 · HR 管理端</Text>
      </div>
      <div style={{ flex: 1, display: 'flex', justifyContent: 'center', alignItems: 'center', background: '#fff', padding: 48 }}>
        <div style={{ width: 360 }}>
          <Title level={2} style={{ marginBottom: 4 }}>HR 登录</Title>
          <Text type="secondary" style={{ marginBottom: 32, display: 'block' }}>登录管理招聘岗位和候选人</Text>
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
            <a onClick={() => navigate('/register')} style={{ cursor: 'pointer' }}>注册 HR 账号</a>
          </div>
        </div>
      </div>
    </div>
  );
}
