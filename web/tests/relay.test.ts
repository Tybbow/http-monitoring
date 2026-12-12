// Quels appels existent pour quel niveau d'accès : `npm test`.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { allowed } from '../server/utils/relay.ts'

const MON = 'JQnOb8zykC'
const CHK = 'a1B2c3D4e5'

test('une page gardée se lit par tout visiteur, en mode public aussi', () => {
  const path = `monitors/${MON}/checks/${CHK}/trace`
  assert.equal(allowed('GET', path, 'public'), true)
  assert.equal(allowed('GET', path, 'admin'), true)
  assert.equal(allowed('GET', `monitors/${MON}/checks/12345/trace`, 'public'), false) // pas un identifiant
  assert.equal(allowed('GET', `monitors/${MON}/checks/${CHK}/trace/x`, 'public'), false)
  assert.equal(allowed('POST', path, 'admin'), false)
})

test('la durée de conservation des pages est un réglage d\'administration', () => {
  assert.equal(allowed('GET', 'settings/traces', 'public'), false)
  assert.equal(allowed('GET', 'settings/traces', 'admin'), true)
  assert.equal(allowed('PUT', 'settings/traces', 'public'), false)
  assert.equal(allowed('PUT', 'settings/traces', 'admin'), true)
})

test('les lectures publiques existantes restent ouvertes', () => {
  assert.equal(allowed('GET', `monitors/${MON}/checks`, 'public'), true)
  assert.equal(allowed('GET', `monitors/${MON}`, 'public'), true)
})

test('les connecteurs d\'alerte sont réservés à l\'administration', () => {
  const id = 'a1B2c3D4e5'
  for (const [method, path] of [['GET', 'channels'], ['POST', 'channels'], ['POST', 'channels/test'], ['PATCH', `channels/${id}`], ['DELETE', `channels/${id}`]]) {
    assert.equal(allowed(method!, path!, 'public'), false, `${method} ${path} en public`)
    assert.equal(allowed(method!, path!, 'admin'), true, `${method} ${path} en administration`)
  }
  assert.equal(allowed('PATCH', 'channels/12345', 'admin'), false) // pas un identifiant
  assert.equal(allowed('GET', `channels/${id}`, 'admin'), false)
})

test('les réglages d\'envoi des mails (mot de passe compris) sont réservés à l\'administration', () => {
  for (const [method, path] of [['GET', 'settings/mail'], ['PUT', 'settings/mail'], ['DELETE', 'settings/mail'], ['POST', 'settings/mail/test']]) {
    assert.equal(allowed(method!, path!, 'public'), false, `${method} ${path} en public`)
    assert.equal(allowed(method!, path!, 'admin'), true, `${method} ${path} en administration`)
  }
})

test('les alertes : réglages communs et modification groupée sont réservés à l\'administration', () => {
  for (const [method, path] of [['GET', 'settings/alerts'], ['PUT', 'settings/alerts'], ['DELETE', 'settings/alerts'], ['GET', 'settings/retention'], ['PUT', 'settings/retention'], ['DELETE', 'settings/retention'], ['POST', 'monitors/alerts']]) {
    assert.equal(allowed(method!, path!, 'public'), false, `${method} ${path} en public`)
    assert.equal(allowed(method!, path!, 'admin'), true, `${method} ${path} en administration`)
  }
})

test('groupes : lecture libre, écriture réservée à l\'administration', () => {
  const G = 'AbCdEfGhIj'
  assert.equal(allowed('GET', 'groups', 'public'), true)
  assert.equal(allowed('POST', 'groups', 'public'), false)
  assert.equal(allowed('POST', 'groups', 'admin'), true)
  assert.equal(allowed('PUT', `groups/${G}/domains`, 'public'), false)
  assert.equal(allowed('PUT', `groups/${G}/domains`, 'admin'), true)
  assert.equal(allowed('DELETE', `groups/${G}`, 'public'), false)
  assert.equal(allowed('DELETE', `groups/${G}`, 'admin'), true)
  assert.equal(allowed('DELETE', 'groups/12', 'admin'), false) // un nombre n\'est pas un identifiant
  assert.equal(allowed('PUT', 'groups/12/domains', 'admin'), false)
  assert.equal(allowed('PATCH', `groups/${G}`, 'public'), false)
  assert.equal(allowed('PATCH', `groups/${G}`, 'admin'), true) // renommer
  assert.equal(allowed('PATCH', 'groups/12', 'admin'), false)
  // alertes d'un groupe : l'écriture est réservée à l'administration, la lecture de l'état et des incidents est libre
  assert.equal(allowed('PUT', `groups/${G}/alerts`, 'public'), false)
  assert.equal(allowed('PUT', `groups/${G}/alerts`, 'admin'), true)
  assert.equal(allowed('PUT', 'groups/12/alerts', 'admin'), false)
  for (const p of ['groups/overview', 'groups/series', 'groups/incidents']) {
    assert.equal(allowed('GET', p, 'public'), true)
    assert.equal(allowed('POST', p, 'public'), false)
  }
})

test('proxy de sortie : réglages et essai réservés à l\'administration', () => {
  assert.equal(allowed('GET', 'settings/proxy', 'public'), false)
  assert.equal(allowed('GET', 'settings/proxy', 'admin'), true)
  assert.equal(allowed('PUT', 'settings/proxy', 'public'), false)
  assert.equal(allowed('PUT', 'settings/proxy', 'admin'), true)
  assert.equal(allowed('DELETE', 'settings/proxy', 'admin'), true)
  assert.equal(allowed('POST', 'settings/proxy/test', 'public'), false)
  assert.equal(allowed('POST', 'settings/proxy/test', 'admin'), true)
})

test('journaux : réglages, aperçu et archive réservés à l\'administration, la réception des lignes à personne', () => {
  for (const p of ['settings/logs', 'logs/preview', 'logs/download']) {
    assert.equal(allowed('GET', p, 'public'), false)
    assert.equal(allowed('GET', p, 'admin'), true)
  }
  assert.equal(allowed('PUT', 'settings/logs', 'public'), false)
  assert.equal(allowed('PUT', 'settings/logs', 'admin'), true)
  assert.equal(allowed('DELETE', 'settings/logs', 'admin'), true)
  // Le serveur web envoie ses lignes avec la clé d'API : aucune route du relais ne l'expose.
  assert.equal(allowed('POST', 'logs/ingest', 'admin'), false)
  assert.equal(allowed('POST', 'logs/ingest', 'public'), false)
})

test('alertes par groupe : destinataires et abonnés réservés à l\'administration', () => {
  assert.equal(allowed('GET', 'groups/alerts', 'public'), false)
  assert.equal(allowed('GET', 'groups/alerts', 'admin'), true)
})
