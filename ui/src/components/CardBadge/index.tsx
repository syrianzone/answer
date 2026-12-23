/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

import { useTranslation } from 'react-i18next';
import { FC } from 'react';
import { Card, Badge } from 'react-bootstrap';
import { Link } from 'react-router-dom';

import classnames from 'classnames';

import { Icon } from '@/components';
import * as Type from '@/common/interface';
import { formatCount } from '@/utils';

import './index.scss';

interface IProps {
  data: Type.BadgeListItem;
  showAwardedCount?: boolean;
  urlSearchParams?: string;
  badgePillType?: 'earned' | 'count';
}

const Index: FC<IProps> = ({
  data,
  badgePillType = 'earned',
  showAwardedCount = false,
  urlSearchParams,
}) => {
  const { t } = useTranslation('translation', { keyPrefix: 'badges' });
  const tierClass =
    data.level === 1
      ? 'badge-medallion--bronze'
      : data.level === 2
        ? 'badge-medallion--silver'
        : data.level === 3
          ? 'badge-medallion--gold'
          : '';

  return (
    <Link
      className={classnames(
        'card text-center badge-card h-100',
        Number(data?.earned_count) > 0 && 'badge-card--earned',
      )}
      to={`/badges/${data.id}${urlSearchParams ? `?${urlSearchParams}` : ''}`}>
      <Card.Body className="d-flex flex-column align-items-center justify-content-center">
        {Number(data?.earned_count) > 0 && badgePillType === 'earned' && (
          <Badge bg="success" pill className="badge-card-pill">
            {`${t('earned')}${
              Number(data?.earned_count) > 1 ? ` ×${data.earned_count}` : ''
            }`}
          </Badge>
        )}

        {badgePillType === 'count' && Number(data?.earned_count) > 1 && (
          <Badge pill bg="secondary" className="badge-card-pill">
            ×{data.earned_count}
          </Badge>
        )}

        <div className={classnames('badge-medallion', tierClass)}>
          {data.icon.startsWith('http') ? (
            <img
              src={data.icon}
              width={48}
              height={48}
              alt={data.name}
              className="badge-medallion-img"
            />
          ) : (
            <Icon
              name={data.icon}
              size="36px"
              className={classnames(
                'lh-1 badge-medallion-icon',
                data.level === 1 && 'bronze',
                data.level === 2 && 'silver',
                data.level === 3 && 'gold',
              )}
            />
          )}
        </div>

        <h6 className="badge-card-title mb-0 mt-3 text-center">{data.name}</h6>
        {showAwardedCount && (
          <div className="badge-card-count small text-secondary mt-1">
            {t('×_awarded', { number: formatCount(data.award_count) })}
          </div>
        )}
      </Card.Body>
    </Link>
  );
};

export default Index;
