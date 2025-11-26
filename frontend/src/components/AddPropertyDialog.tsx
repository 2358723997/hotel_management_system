import React, { useState } from 'react';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from './ui/dialog';
import { Button } from './ui/button';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { propertyService } from '../services/property';
import { CreatePropertyRequest } from '../types/property';

interface AddPropertyDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onPropertyAdded: () => void;
}

export const AddPropertyDialog: React.FC<AddPropertyDialogProps> = ({
  open,
  onOpenChange,
  onPropertyAdded
}) => {
  const [formData, setFormData] = useState<CreatePropertyRequest>({
    name: '',
    address: '',
    phone: '',
    description: '',
    status: 'active'
  });
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!formData.name.trim()) {
      alert('请输入房源名称');
      return;
    }

    try {
      setLoading(true);
      await propertyService.createProperty(formData);

      // 重置表单
      setFormData({
        name: '',
        address: '',
        phone: '',
        description: '',
        status: 'active'
      });

      // 关闭对话框
      onOpenChange(false);

      // 刷新房源列表
      onPropertyAdded();

      alert('房源添加成功！');
    } catch (error) {
      console.error('添加房源失败:', error);
      alert('添加房源失败，请重试');
    } finally {
      setLoading(false);
    }
  };

  const handleInputChange = (field: keyof CreatePropertyRequest, value: string) => {
    setFormData(prev => ({
      ...prev,
      [field]: value
    }));
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[425px]">
        <DialogHeader>
          <DialogTitle>添加房源</DialogTitle>
          <DialogDescription>
            填写房源信息，创建新的酒店或民宿房源。
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="name">房源名称 *</Label>
            <Input
              id="name"
              placeholder="请输入房源名称"
              value={formData.name}
              onChange={(e) => handleInputChange('name', e.target.value)}
              required
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="address">地址</Label>
            <Input
              id="address"
              placeholder="请输入房源地址"
              value={formData.address}
              onChange={(e) => handleInputChange('address', e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="phone">联系电话</Label>
            <Input
              id="phone"
              placeholder="请输入联系电话"
              value={formData.phone}
              onChange={(e) => handleInputChange('phone', e.target.value)}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="description">描述</Label>
            <Input
              id="description"
              placeholder="请输入房源描述"
              value={formData.description}
              onChange={(e) => handleInputChange('description', e.target.value)}
            />
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={loading}
            >
              取消
            </Button>
            <Button type="submit" disabled={loading}>
              {loading ? '添加中...' : '添加房源'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
};