'use server'

import {
  CreateOnboardingWorkflowResponseSchema,
  TemporalService,
} from '@buf/kevinmichaelchen_temporalapis.bufbuild_es/temporal/v1beta1/api_pb'
import { toJson } from '@bufbuild/protobuf'
import { timestampFromDate } from '@bufbuild/protobuf/wkt'
import { createClient } from '@connectrpc/connect'
import { createConnectTransport } from '@connectrpc/connect-web'

const temporalClient = createClient(
  TemporalService,
  createConnectTransport({
    baseUrl: 'http://localhost:8081',
  }),
)

export async function createOnboardingWorkflow({
  orgName,
  profileName,
  start,
  end,
}: {
  orgName: string
  profileName: string
  start: Date
  end: Date
}) {
  const response = await temporalClient.createOnboardingWorkflow({
    org: {
      name: orgName,
    },
    license: {
      start: timestampFromDate(start),
      end: timestampFromDate(end),
    },
    profile: {
      fullName: profileName,
    },
  })

  // Only plain, serializable objects can cross the server/client boundary.
  return toJson(CreateOnboardingWorkflowResponseSchema, response)
}
