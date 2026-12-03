import React, { useEffect, useState } from 'react';
import LabsSettingsPanel, { LABS_FEATURES } from './LabsSettingsPanel';
import SpicySettingsPanel from './SpicySettingsPanel';
import { useT } from '../lib/i18nContext';

const GAME_TYPE_OPTIONS = [
  { value: 'top_vs_bottom', labelKey: 'globalFilter.gameType.topVsBottom' },
  { value: 'melee', labelKey: 'globalFilter.gameType.melee' },
  { value: 'one_on_one', labelKey: 'globalFilter.gameType.oneOnOne' },
  { value: 'free_for_all', labelKey: 'globalFilter.gameType.freeForAll' },
  { value: 'use_map_settings', labelKey: 'globalFilter.gameType.useMapSettings' },
];

const MAP_KIND_OPTIONS = [
  { value: 'regular', labelKey: 'globalFilter.mapKind.regular' },
  { value: 'money', labelKey: 'globalFilter.mapKind.money' },
];

const ALL_GAME_TYPES = GAME_TYPE_OPTIONS.map((o) => o.value);
const ALL_MAP_KINDS = MAP_KIND_OPTIONS.map((o) => o.value);

const DEFAULT_CONFIG = {
  game_types: [...ALL_GAME_TYPES],
  exclude_short_games: true,
  exclude_computers: true,
  map_kinds: [...ALL_MAP_KINDS],
};

// An empty list on the wire means "impose no constraint", which is the same
// thing as every value being selected. Showing it as nothing selected was the
// one genuinely confusing part of this panel: Map Type arrived full and Game
// Type arrived empty while both let everything through.
//
// The empty form is kept on the wire rather than written out, because the four
// game types here are not the whole vocabulary. A replay of some other type
// passes an unconstrained filter and would be dropped by one listing all four,
// so "everything selected" has to keep meaning "no constraint".
const expandForDisplay = (values, allValues) => (values.length === 0 ? [...allValues] : values);
const collapseForSave = (values, allValues) =>
  (values.length === 0 || values.length >= allValues.length ? [] : values);

const normalizeStringList = (values) => {
  if (!Array.isArray(values)) return [];
  return Array.from(
    new Set(
      values
        .map((value) => String(value || '').trim().toLowerCase())
        .filter(Boolean),
    ),
  ).sort((a, b) => a.localeCompare(b));
};

const normalizeConfig = (config) => ({
  game_types: normalizeStringList(config?.game_types),
  exclude_short_games: config?.exclude_short_games !== false,
  exclude_computers: config?.exclude_computers !== false,
  map_kinds: normalizeStringList(config?.map_kinds),
});

function PillRow({ heading, options, selectedValues, onToggle }) {
  const t = useT();
  const selected = Array.isArray(selectedValues) ? selectedValues : [];
  return (
    <div className="global-filter-dimension">
      <h3>{heading}</h3>
      <div className="global-filter-option-list">
        {options.map((option) => {
          const isSelected = selected.includes(option.value);
          const className = `workflow-filter-pill${isSelected ? ' workflow-filter-pill-active' : ''}`;
          return (
            <button
              key={`${heading}-${option.value}`}
              type="button"
              className={className}
              onClick={() => onToggle(option.value)}
            >
              {t(option.labelKey)}
            </button>
          );
        })}
      </div>
    </div>
  );
}

function GlobalReplayFilterModal({
  config,
  saving,
  error,
  onClose,
  onSave,
  featureFlags,
  featureFlagsSaving,
  featureFlagsMessage,
  featureFlagsMessageIsError,
  onFeatureFlagToggle,
  libraryMessage,
  replayDirInput,
  savedReplayDir,
  librarySettingsLoading,
  librarySettingsSaving,
  isSampleSet,
  detectedReplayDir,
  sampleSetLoading,
  onReplayDirChange,
  onSaveReplayDir,
  onLoadSampleSet,
  onUseDetectedFolder,
  onDismissMessage,
  initialTab = 'folder',
}) {
  const t = useT();
  const [formState, setFormState] = useState(DEFAULT_CONFIG);
  const [settingsTab, setSettingsTab] = useState(initialTab);
  // Labs is hidden while there is nothing in it, rather than removed: an empty
  // tab invites a click that goes nowhere, and the next preview brings it back
  // with no further work here.
  const labsAvailable = LABS_FEATURES.length > 0;

  const folderBusy = librarySettingsLoading || librarySettingsSaving || sampleSetLoading;
  const replayDirDirty = String(replayDirInput || '').trim() !== String(savedReplayDir || '').trim();
  const detectedIsCurrent = Boolean(detectedReplayDir) && String(detectedReplayDir).trim() === String(savedReplayDir || '').trim();
  // Colour by the message itself, not the library status: an error can arrive
  // while the folder is still happily loading, and it must still show red.
  const libraryMessageIsSuccess = libraryMessage === t('library.folderSaved') || libraryMessage === t('library.switchedToExamples');

  useEffect(() => {
    if (settingsTab === 'labs' && !labsAvailable) setSettingsTab('folder');
  }, [settingsTab, labsAvailable]);

  useEffect(() => {
    setFormState(normalizeConfig(config || DEFAULT_CONFIG));
  }, [config]);

  // The panel saves itself. There is nothing to defer: the filter is a
  // predicate the in-memory library applies at query time, so applying it is an
  // atomic pointer swap and a refetch, not an ingest. A Save button implied a
  // cost that no longer exists, and a Cancel button implied edits could be
  // taken back, which no other panel here offers.
  const commit = (nextState) => {
    setFormState(nextState);
    onSave({
      ...normalizeConfig(nextState),
      game_types: collapseForSave(nextState.game_types, ALL_GAME_TYPES),
      map_kinds: collapseForSave(nextState.map_kinds, ALL_MAP_KINDS),
    });
  };

  const toggleArrayValue = (field, value, allValues) => {
    const current = expandForDisplay(
      Array.isArray(formState[field]) ? formState[field] : [],
      allValues,
    );
    // Every value off and every value on mean the same thing, so the empty
    // state is simply unreachable: the last selected pill does not turn off.
    if (current.includes(value) && current.length === 1) return;
    const next = current.includes(value)
      ? current.filter((entry) => entry !== value)
      : [...current, value].sort((a, b) => a.localeCompare(b));
    commit({ ...formState, [field]: next });
  };

  const setExclusion = (field, checked) => commit({ ...formState, [field]: checked });

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal-content global-filter-modal settings-filter-modal" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header settings-modal-header">
          <div className="settings-modal-header-row">
            <h2>{t('globalFilter.title')}</h2>
            <button type="button" onClick={onClose} className="btn-close">×</button>
          </div>
          <div className="workflow-production-tabs settings-modal-main-tabs" role="tablist">
            <button
              type="button"
              role="tab"
              aria-selected={settingsTab === 'folder'}
              className={`workflow-production-tab${settingsTab === 'folder' ? ' workflow-production-tab-active' : ''}`}
              onClick={() => setSettingsTab('folder')}
            >
              {t('globalFilter.tab.folder')}
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={settingsTab === 'scope'}
              className={`workflow-production-tab${settingsTab === 'scope' ? ' workflow-production-tab-active' : ''}`}
              onClick={() => setSettingsTab('scope')}
            >
              {t('globalFilter.tab.scope')}
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={settingsTab === 'spicy'}
              aria-label={t('globalFilter.tab.spicy')}
              title={t('globalFilter.tab.spicy')}
              className={`workflow-production-tab${settingsTab === 'spicy' ? ' workflow-production-tab-active' : ''}`}
              onClick={() => setSettingsTab('spicy')}
            >
              <span aria-hidden="true">🌶️</span>
            </button>
            {labsAvailable ? (
              <button
                type="button"
                role="tab"
                aria-selected={settingsTab === 'labs'}
                className={`workflow-production-tab${settingsTab === 'labs' ? ' workflow-production-tab-active' : ''}`}
                onClick={() => setSettingsTab('labs')}
              >
                {t('globalFilter.tab.labs')}
              </button>
            ) : null}
          </div>
        </div>
        {settingsTab === 'folder' ? (
          <div className="edit-form ingest-form ingest-form-plain settings-modal-tab-panel">
            {libraryMessage ? (
              <div
                className={`ingest-header-message ${libraryMessageIsSuccess ? 'is-success' : 'is-error'}`}
                role="status"
              >
                <span className="ingest-header-message-text" title={libraryMessage}>{libraryMessage}</span>
                <button
                  type="button"
                  className="ingest-message-dismiss"
                  aria-label={t('common.dismiss')}
                  onClick={onDismissMessage}
                >
                  ×
                </button>
              </div>
            ) : null}

            <div className="ingest-plain-block">
              <div className="ingest-title">{t('library.folderPath')}</div>
              <div className="ingest-field ingest-path-field">
                <div className="ingest-path-row">
                  <input
                    type="text"
                    value={replayDirInput}
                    placeholder={librarySettingsLoading ? t('library.loadingFolder') : '/path/to/replays'}
                    disabled={folderBusy}
                    onChange={(e) => onReplayDirChange(e.target.value)}
                  />
                  <button
                    type="button"
                    className="btn-save"
                    disabled={folderBusy || !replayDirDirty}
                    onClick={onSaveReplayDir}
                  >
                    {librarySettingsSaving ? t('globalFilter.saving') : t('library.saveFolder')}
                  </button>
                </div>
                <span className="ingest-helper-text">
                  {t('library.folderHelp')}
                </span>
              </div>
            </div>

            <div className="ingest-plain-block">
              <label className="global-filter-toggle">
                <input
                  type="checkbox"
                  checked={Boolean(featureFlags?.disable_complete_replays)}
                  disabled={featureFlagsSaving}
                  onChange={(e) => onFeatureFlagToggle('disable_complete_replays', e.target.checked)}
                />
                <span>{t('library.completeGamesOptOut')}</span>
              </label>
              {featureFlagsMessage ? (
                <span className={featureFlagsMessageIsError ? 'error-message' : 'ingest-helper-text'}>
                  {featureFlagsMessage}
                </span>
              ) : null}
            </div>

            <div className="ingest-section-row">
              <div className="ingest-plain-block ingest-col">
                <div className="ingest-title">{t('library.yourReplays')}</div>
                {detectedReplayDir && !detectedIsCurrent ? (
                  <>
                    <span className="ingest-helper-text">{t('library.switchHelp')}</span>
                    <button
                      type="button"
                      className="btn-save ingest-start"
                      disabled={folderBusy}
                      onClick={onUseDetectedFolder}
                    >
                      {t('library.useMyFolder')}
                    </button>
                    <span className="ingest-helper-text" title={detectedReplayDir}>{detectedReplayDir}</span>
                  </>
                ) : detectedIsCurrent ? (
                  <span className="ingest-helper-text">{t('library.onDetectedFolder')}</span>
                ) : (
                  <span className="ingest-helper-text">{t('library.setFolderHelp')}</span>
                )}
              </div>

              <div className="ingest-plain-block ingest-col">
                <div className="ingest-title">{t('library.exampleReplays')}</div>
                {!isSampleSet ? (
                  <div className="ingest-sample-col">
                    <button
                      type="button"
                      className="btn-save ingest-load-sample"
                      disabled={folderBusy}
                      onClick={onLoadSampleSet}
                    >
                      {sampleSetLoading ? t('library.switchingToExamples') : t('library.loadExamples')}
                    </button>
                    <span className="ingest-helper-text">{t('library.examplesHelp')}</span>
                  </div>
                ) : (
                  <div className="ingest-sample-col">
                    <span className="ingest-helper-text ingest-sample-active">{t('library.usingExamples')}</span>
                    <button
                      type="button"
                      className="btn-save ingest-load-sample"
                      disabled={folderBusy}
                      onClick={onLoadSampleSet}
                    >
                      {sampleSetLoading ? t('library.switchingToExamples') : t('library.reloadExamples')}
                    </button>
                  </div>
                )}
              </div>
            </div>
          </div>
        ) : settingsTab === 'scope' ? (
          <div className="edit-form settings-modal-tab-panel global-filter-panel">
            {error ? <div className="error-message">{error}</div> : null}

            <div className="global-filter-dimension">
              <h3>{t('globalFilter.exclude')}</h3>
              <div className="global-filter-toggle-grid">
                <label className="global-filter-toggle">
                  <input
                    type="checkbox"
                    checked={formState.exclude_short_games}
                    onChange={(e) => setExclusion('exclude_short_games', e.target.checked)}
                  />
                  <span>{t('globalFilter.excludeShort')}</span>
                </label>
                <label className="global-filter-toggle">
                  <input
                    type="checkbox"
                    checked={formState.exclude_computers}
                    onChange={(e) => setExclusion('exclude_computers', e.target.checked)}
                  />
                  <span>{t('globalFilter.excludeComputers')}</span>
                </label>
              </div>
            </div>

            <PillRow
              heading={t('globalFilter.gameType')}
              options={GAME_TYPE_OPTIONS}
              selectedValues={expandForDisplay(formState.game_types, ALL_GAME_TYPES)}
              onToggle={(value) => toggleArrayValue('game_types', value, ALL_GAME_TYPES)}
            />

            <PillRow
              heading={t('globalFilter.mapType')}
              options={MAP_KIND_OPTIONS}
              selectedValues={expandForDisplay(formState.map_kinds, ALL_MAP_KINDS)}
              onToggle={(value) => toggleArrayValue('map_kinds', value, ALL_MAP_KINDS)}
            />
          </div>
        ) : settingsTab === 'spicy' ? (
          <div className="edit-form settings-modal-tab-panel">
            <SpicySettingsPanel
              allCores={Boolean(featureFlags?.engine_pass_all_cores)}
              flagsSaving={featureFlagsSaving}
              onFeatureFlagToggle={onFeatureFlagToggle}
            />
            {featureFlagsMessage && featureFlagsMessageIsError ? <div className="error-message">{featureFlagsMessage}</div> : null}
          </div>
        ) : (
          <div className="edit-form ingest-form settings-modal-tab-panel">
            <LabsSettingsPanel
              flags={featureFlags}
              saving={featureFlagsSaving}
              message={featureFlagsMessage}
              messageIsError={featureFlagsMessageIsError}
              onToggle={onFeatureFlagToggle}
            />
          </div>
        )}
      </div>
    </div>
  );
}

export default GlobalReplayFilterModal;
