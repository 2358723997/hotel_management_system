import React from 'react';
import { Button } from '../ui/button';

export const Header: React.FC = () => {
  return (
    <header className="border-b bg-background">
      <div className="container mx-auto px-4 py-4 flex justify-between items-center">
        <div className="flex items-center space-x-2">
          <h1 className="text-2xl font-bold text-primary">酒店民宿管理系统</h1>
        </div>
        <nav className="flex items-center space-x-4">
          <Button variant="ghost">房源管理</Button>
          <Button variant="ghost">订单管理</Button>
          <Button variant="ghost">客户管理</Button>
          <Button variant="ghost">财务管理</Button>
        </nav>
      </div>
    </header>
  );
};