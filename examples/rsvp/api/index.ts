import { DynamoDBClient, GetItemCommand, PutItemCommand } from '@aws-sdk/client-dynamodb'
import { respond, type Request, type Answer, type Ballots } from './rsvp'

const db = new DynamoDBClient({})
const TableName = process.env.PERCHKIT_TABLE!
const slug = process.env.PERCHKIT_SLUG!
const key = (id: string) => ({ pk: { S: 'APPDATA#' + slug }, sk: { S: 'RSVP#' + id } })

const ballots: Ballots = {
  async read(id) {
    const result = await db.send(new GetItemCommand({ TableName, Key: key(id), ConsistentRead: true }))
    return (result.Item?.answer.S as Answer) ?? null
  },
  async saveOnce(id, answer) {
    try {
      await db.send(
        new PutItemCommand({
          TableName,
          Item: { ...key(id), answer: { S: answer }, answeredAt: { S: new Date().toISOString() } },
          ConditionExpression: 'attribute_not_exists(pk)',
        }),
      )
      return answer
    } catch (error) {
      if (error instanceof Error && error.name === 'ConditionalCheckFailedException') {
        const saved = await ballots.read(id)
        if (saved) return saved
      }
      throw error
    }
  },
}

export const handler = (event: Request) => respond(event, slug, ballots)
