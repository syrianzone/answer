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

import { useState } from 'react';
import { Dropdown } from 'react-bootstrap';
import { useTranslation } from 'react-i18next';

import { Icon } from '@/components';
import {
  appearanceThemes,
  applyFont,
  getAppearance,
  getAppearanceName,
  getAppearanceShortName,
  getFontPreference,
  saveGuestAppearance,
  type FontPreference,
} from '@/common/appearance';
import { useToast } from '@/hooks';
import { updateUserInterface } from '@/services';
import { loggedUserInfoStore, themeSettingStore } from '@/stores';
import { changeTheme } from '@/utils/common';
import { getCurrentTheme, getCurrentLang } from '@/utils/localize';

import './index.scss';

const CheckIcon = () => (
  <svg
    aria-hidden="true"
    className="sz-appearance-check"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2.5"
    strokeLinecap="round"
    strokeLinejoin="round">
    <polyline points="20 6 9 17 4 12" />
  </svg>
);

const Swatch = ({
  bg,
  primary,
  size = 'sm',
  active = false,
  interactive = false,
}: {
  bg: string;
  primary: string;
  size?: 'sm' | 'trigger';
  active?: boolean;
  interactive?: boolean;
}) => (
  <span
    aria-hidden="true"
    className={[
      'sz-appearance-swatch',
      size === 'trigger' && 'sz-appearance-swatch--trigger',
      active && 'is-active',
      interactive && 'is-interactive',
    ]
      .filter(Boolean)
      .join(' ')}
    style={{
      background: bg,
      borderColor: primary,
    }}>
    <span style={{ background: primary }} />
  </span>
);

export default function AppearanceMenu() {
  const { t, i18n } = useTranslation();
  const language = i18n.language || 'ar';
  const isArabic = language.toLowerCase().startsWith('ar');
  const triggerLabel = isArabic ? 'المظهر والخط' : 'Appearance & Font';
  const themeHeading = isArabic ? 'المظهر' : 'Appearance';
  const fontHeading = isArabic ? 'الخط' : 'Font';

  const user = loggedUserInfoStore((state) => state.user);
  const defaultTheme = themeSettingStore((state) => state.color_scheme);
  const [guestSelection, setGuestSelection] = useState<string>();
  const [currentFont, setCurrentFont] = useState<FontPreference>(() =>
    getFontPreference(),
  );
  const [saving, setSaving] = useState(false);
  const toast = useToast();

  const selected = user.username
    ? getCurrentTheme()
    : (guestSelection ?? getCurrentTheme() ?? defaultTheme);
  const activeTheme = getAppearance(selected);

  const madarThemes = appearanceThemes.filter((item) => item.group === 'madar');
  const heritageThemes = appearanceThemes.filter(
    (item) => item.group === 'heritage',
  );
  const circleThemes = appearanceThemes.filter(
    (item) => item.group !== 'madar' && item.group !== 'heritage',
  );

  const fontOptions: Array<[FontPreference, string]> = isArabic
    ? [
        ['ibm-plex', 'خط Plex'],
        ['system', 'خط الجهاز'],
      ]
    : [
        ['ibm-plex', 'Plex'],
        ['system', 'System'],
      ];

  const handleThemeChange = async (id: string) => {
    if (id === selected || saving) return;
    if (!user.username) {
      saveGuestAppearance(id);
      setGuestSelection(id);
      changeTheme(id);
      return;
    }

    setSaving(true);
    try {
      await updateUserInterface({
        language: user.language || getCurrentLang(),
        color_scheme: id,
      });
      const current = loggedUserInfoStore.getState().user;
      loggedUserInfoStore.getState().update({ ...current, color_scheme: id });
      changeTheme(id);
    } catch {
      toast.onShow({
        msg: t('appearance_save_failed', {
          defaultValue: isArabic
            ? 'تعذّر حفظ المظهر. جرّب مرة تانية.'
            : 'Could not save the appearance. Please try again.',
        }),
        variant: 'danger',
      });
    } finally {
      setSaving(false);
    }
  };

  const handleFontChange = (font: FontPreference) => {
    setCurrentFont(font);
    applyFont(font);
  };

  return (
    <Dropdown align="end" autoClose="outside" className="sz-appearance me-1">
      <Dropdown.Toggle
        variant="link"
        id="answer-appearance-toggle"
        className="sz-appearance-trigger no-toggle"
        aria-label={triggerLabel}
        title={triggerLabel}>
        {activeTheme ? (
          <Swatch
            bg={activeTheme.bg}
            primary={activeTheme.primary}
            size="trigger"
          />
        ) : (
          <Icon name="palette" className="fs-5 lh-1" />
        )}
      </Dropdown.Toggle>

      <Dropdown.Menu
        as="div"
        className="sz-appearance-popover"
        aria-label={triggerLabel}>
        <div className="sz-appearance-body" dir={isArabic ? 'rtl' : 'ltr'}>
          <p id="sz-appearance-theme-label" className="sz-appearance-heading">
            {themeHeading}
          </p>

          <div role="group" aria-labelledby="sz-appearance-theme-label">
            {madarThemes.length > 0 && (
              <div className="sz-appearance-grid">
                {madarThemes.map((option) => {
                  const isActive = selected === option.id;
                  return (
                    <button
                      key={option.id}
                      type="button"
                      aria-pressed={isActive}
                      disabled={saving}
                      onClick={() => handleThemeChange(option.id)}
                      className={`sz-appearance-pill ${isActive ? 'is-active' : ''}`}>
                      <Swatch bg={option.bg} primary={option.primary} />
                      <span className="sz-appearance-pill-label">
                        {getAppearanceShortName(option, language)}
                      </span>
                      {isActive && <CheckIcon />}
                    </button>
                  );
                })}
              </div>
            )}

            {heritageThemes.length > 0 && (
              <div className="sz-appearance-heritage">
                {heritageThemes.map((option) => {
                  const isActive = selected === option.id;
                  return (
                    <button
                      key={option.id}
                      type="button"
                      aria-pressed={isActive}
                      disabled={saving}
                      onClick={() => handleThemeChange(option.id)}
                      className={`sz-appearance-pill sz-appearance-pill--grow ${isActive ? 'is-active' : ''}`}>
                      <Swatch bg={option.bg} primary={option.primary} />
                      <span className="sz-appearance-pill-label">
                        {getAppearanceShortName(option, language)}
                      </span>
                      {isActive && <CheckIcon />}
                    </button>
                  );
                })}
              </div>
            )}

            <div className="sz-appearance-circles">
              {circleThemes.map((option) => {
                const isActive = selected === option.id;
                const name = getAppearanceName(option, language);
                return (
                  <button
                    key={option.id}
                    type="button"
                    aria-label={name}
                    aria-pressed={isActive}
                    title={name}
                    disabled={saving}
                    onClick={() => handleThemeChange(option.id)}
                    className="sz-appearance-circle-btn">
                    <Swatch
                      bg={option.bg}
                      primary={option.primary}
                      active={isActive}
                      interactive
                    />
                  </button>
                );
              })}
            </div>
          </div>

          <p
            id="sz-appearance-font-label"
            className="sz-appearance-heading sz-appearance-heading--spaced">
            {fontHeading}
          </p>

          <div
            role="group"
            aria-labelledby="sz-appearance-font-label"
            className="sz-appearance-fonts">
            {fontOptions.map(([id, fontLabel]) => {
              const isActive = currentFont === id;
              return (
                <button
                  key={id}
                  type="button"
                  aria-pressed={isActive}
                  onClick={() => handleFontChange(id)}
                  className={`sz-appearance-pill sz-appearance-pill--grow ${isActive ? 'is-active' : ''}`}>
                  <span>{fontLabel}</span>
                  {isActive && <CheckIcon />}
                </button>
              );
            })}
          </div>
        </div>
      </Dropdown.Menu>
    </Dropdown>
  );
}
