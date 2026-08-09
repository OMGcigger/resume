import { useState } from 'react';
import { Button, Form, Input, Card, message, Radio } from 'antd';
import { useNavigate } from 'react-router-dom';
import api from '../api/request';

export default function Register() {
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const onFinish = async (values) => {
    setLoading(true);
    try {
      await api.post('/register', values);
      message.success('注册成功，请登录');
      navigate('/login');
    } catch (e) {
      message.error(e.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '100vh', background: '#f0f2f5' }}>
      <Card title="注册账号" style={{ width: 400 }}>
        <Form onFinish={onFinish} layout="vertical" initialValues={{ role: 'hr' }}>
          <Form.Item name="username" rules={[{ required: true, message: '请输入用户名' }]}>
            <Input placeholder="用户名" />
          </Form.Item>
          <Form.Item name="password" rules={[{ required: true, message: '请输入密码' }]}>
            <Input.Password placeholder="密码" />
          </Form.Item>
          <Form.Item name="role" label="角色">
            <Radio.Group>
              <Radio.Button value="hr">HR</Radio.Button>
              <Radio.Button value="candidate">候选人</Radio.Button>
            </Radio.Group>
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" loading={loading} block>注册</Button>
          </Form.Item>
        </Form>
        <div style={{ textAlign: 'center' }}>
          已有账号？<a href="#" onClick={() => navigate('/login')}>去登录</a>
        </div>
      </Card>
    </div>
  );
}
