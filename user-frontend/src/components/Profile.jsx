import { useEffect, useState } from 'react';
import { Form, Input, Button, message, Spin } from 'antd';
import api from '../api/request';

export default function Profile() {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [pageLoading, setPageLoading] = useState(true);

  useEffect(() => {
    api.get('/profile')
      .then((res) => {
        if (res.data) form.setFieldsValue(res.data);
      })
      .catch(() => {})
      .finally(() => setPageLoading(false));
  }, []);

  const onFinish = async (values) => {
    setLoading(true);
    try {
      await api.post('/profile', values);
      message.success('档案保存成功');
    } catch (e) {
      message.error(e.message);
    } finally {
      setLoading(false);
    }
  };

  if (pageLoading) return <Spin />;

  return (
    <Form form={form} layout="vertical" onFinish={onFinish} style={{ maxWidth: 500 }}>
      <Form.Item name="name" label="姓名" rules={[{ required: true, message: '必填' }]}>
        <Input />
      </Form.Item>
      <Form.Item name="phone" label="联系电话" rules={[{ required: true, message: '必填' }]}>
        <Input />
      </Form.Item>
      <Form.Item name="education" label="最高学历">
        <Input placeholder="如：本科、硕士" />
      </Form.Item>
      <Form.Item name="school" label="毕业院校">
        <Input />
      </Form.Item>
      <Form.Item name="experience" label="工作/项目经历">
        <Input.TextArea rows={4} placeholder="描述你的工作经历或项目经验" />
      </Form.Item>
      <Form.Item name="skills" label="核心技能标签">
        <Input placeholder="如：Go、Python、React、MySQL" />
      </Form.Item>
      <Form.Item>
        <Button type="primary" htmlType="submit" loading={loading}>保存档案</Button>
      </Form.Item>
    </Form>
  );
}
