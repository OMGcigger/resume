import { useState } from 'react';
import { Button, Form, Input, message, Typography } from 'antd';
import { UserOutlined, LockOutlined, FileTextOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import api from '../api/request';

const { Title, Text } = Typography;

export default function Register() {
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const onFinish = async (values) => {
    if (values.password !== values.confirmPassword) {
      message.error('两次密码不一致');
      return;
    }
    setLoading(true);
    try {
      await api.post('/register', { username: values.username, password: values.password, role: 'candidate' });
      message.success('注册成功，请登录');
      navigate('/login');
    } catch (e) {
      message.error(e.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ minHeight: '100vh', display: 'flex' }}>
      <div style={{ flex: 1, background: 'linear-gradient(135deg, #1677ff 0%, #0958d9 100%)', display: 'flex', flexDirection: 'column', justifyContent: 'center', alignItems: 'center', padding: 48 }}>
        <FileTextOutlined style={{ fontSize: 80, color: 'rgba(255,255,255,0.9)', marginBottom: 24 }} />
        <Title level={1} style={{ color: '#fff', marginBottom: 8 }}>聘GO</Title>
        <Text style={{ color: 'rgba(255,255,255,0.7)', fontSize: 16 }}>加入我们，发现理想岗位</Text>
      </div>
      <div style={{ flex: 1, display: 'flex', justifyContent: 'center', alignItems: 'center', background: '#fff', padding: 48 }}>
        <div style={{ width: 360 }}>
          <Title level={2} style={{ marginBottom: 4 }}>创建账号</Title>
          <Text type="secondary" style={{ marginBottom: 32, display: 'block' }}>注册候选人账号开始求职</Text>
          <Form onFinish={onFinish} layout="vertical" size="large">
            <Form.Item name="username" rules={[{ required: true, message: '请输入用户名' }]}>
              <Input prefix={<UserOutlined />} placeholder="用户名" />
            </Form.Item>
            <Form.Item name="password" rules={[{ required: true, message: '请输入密码' }, { min: 6, message: '密码至少6位' }]}>
              <Input.Password prefix={<LockOutlined />} placeholder="密码（至少6位）" />
            </Form.Item>
            <Form.Item name="confirmPassword" rules={[{ required: true, message: '请确认密码' }]}>
              <Input.Password prefix={<LockOutlined />} placeholder="确认密码" />
            </Form.Item>
            <Form.Item style={{ marginTop: 32 }}>
              <Button type="primary" htmlType="submit" loading={loading} block style={{ height: 44, borderRadius: 8 }}>注册</Button>
            </Form.Item>
          </Form>
          <div style={{ textAlign: 'center' }}>
            <Text type="secondary">已有账号？</Text>{' '}
            <a onClick={() => navigate('/login')} style={{ cursor: 'pointer' }}>去登录</a>
          </div>
        </div>
      </div>
    </div>
  );
}
