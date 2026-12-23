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

import { FC } from 'react';
import { Card, Badge } from 'react-bootstrap';
import { useTranslation } from 'react-i18next';

import classnames from 'classnames';

import * as Type from '@/common/interface';
import { Icon } from '@/components';
import { formatCount } from '@/utils';

interface IProps {
  data: Type.BadgeInfo;
}

const Index: FC<IProps> = ({ data }) => {
  const { t } = useTranslation('translation', { keyPrefix: 'badges' });

  if (!data?.id) {
    return null;
  }

  const tierClass =
    data?.level === 1
      ? 'badge-medallion--bronze'
      : data?.level === 2
        ? 'badge-medallion--silver'
        : data?.level === 3
          ? 'badge-medallion--gold'
          : '';

  return (
    <Card className="mb-4 badge-detail-card">
      <Card.Body className="d-flex flex-column flex-sm-row align-items-center align-items-sm-start gap-3 p-4">
        <div
          className={classnames(
            'badge-medallion badge-medallion--lg flex-shrink-0',
            tierClass,
          )}>
          {data.icon?.startsWith('http') ? (
            <img
              src={data.icon}
              width={56}
              height={56}
              alt={data.name}
              className="badge-medallion-img"
            />
          ) : (
            <Icon
              name={data?.icon}
              size="44px"
              className={classnames(
                'lh-1 badge-medallion-icon',
                data?.level === 1 && 'bronze',
                data?.level === 2 && 'silver',
                data?.level === 3 && 'gold',
              )}
            />
          )}
        </div>
        <div className="text-center text-sm-start">
          <h4 className="mb-1">{data.name}</h4>
          <div
            className="text-body"
            dangerouslySetInnerHTML={{ __html: data.description || '' }}
          />

          {!data.is_single && (
            <div className="small text-secondary mt-2">
              {t('can_earn_multiple')}
            </div>
          )}

          {(data.award_count > 0 || data.earned_count > 0) && (
            <div className="small d-flex flex-wrap align-items-center justify-content-center justify-content-sm-start gap-2 mt-3">
              {data.award_count > 0 && (
                <span className="text-secondary">
                  {t('×_awarded', { number: formatCount(data.award_count) })}
                </span>
              )}

              {data.earned_count > 1 && (
                <Badge bg="success" pill>
                  {t('earned_×', { number: data.earned_count })}
                </Badge>
              )}
              {data.earned_count === 1 && (
                <Badge bg="success" pill>
                  {t('earned')}
                </Badge>
              )}
            </div>
          )}
        </div>
      </Card.Body>
    </Card>
  );
};

export default Index;
