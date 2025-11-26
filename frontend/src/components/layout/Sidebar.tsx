import React from 'react';
import { Button } from '../ui/button';
import { Link, useLocation } from 'react-router-dom';

export const Sidebar: React.FC = () => {
  const location = useLocation();

  const isActive = (path: string) => {
    return location.pathname === path;
  };

  return (
    <aside className="w-64 border-r bg-background">
      <div className="p-4 space-y-2">
        <h2 className="text-lg font-semibold mb-4">管理菜单</h2>
        <div className="space-y-1">
          <Link to="/properties">
            <Button
              variant={isActive('/properties') ? 'secondary' : 'ghost'}
              className="w-full justify-start"
            >
              房源管理
            </Button>
          </Link>
          <Link to="/room-types">
            <Button
              variant={isActive('/room-types') ? 'secondary' : 'ghost'}
              className="w-full justify-start"
            >
              房型管理
            </Button>
          </Link>
          <Link to="/rooms">
            <Button
              variant={isActive('/rooms') ? 'secondary' : 'ghost'}
              className="w-full justify-start"
            >
              房间管理
            </Button>
          </Link>
          <Button variant="ghost" className="w-full justify-start">
            订单管理
          </Button>
          <Button variant="ghost" className="w-full justify-start">
            客户管理
          </Button>
          <Button variant="ghost" className="w-full justify-start">
            入住管理
          </Button>
          <Button variant="ghost" className="w-full justify-start">
            财务管理
          </Button>
        </div>
      </div>
    </aside>
  );
};